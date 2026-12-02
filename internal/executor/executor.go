package executor

import (
	"context"
	"ordin/internal/domain"
	"ordin/internal/file_operations"
	"ordin/internal/logger"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"golang.org/x/sync/errgroup"
)

type Execution struct {
	journal      *logger.Journal
	actions      []domain.Action
	trashPath    string
	res          *domain.RunRes
	operationID  *atomic.Uint64
	log_file     *os.File
	err_log_file *os.File
}

func NewExecution(path string, errPath string, trashPath string, actions []domain.Action) (*Execution, error) {

	journal := &logger.Journal{Mu: sync.Mutex{}, Path: path, ErrPath: errPath}

	log_file, err := logger.GetFileWriter(path)
	if err != nil {
		return nil, err
	}

	err_file, err := logger.GetFileWriter(errPath)
	if err != nil {
		return nil, err
	}

	return &Execution{
		actions:      actions,
		trashPath:    trashPath,
		res:          new(domain.RunRes),
		operationID:  new(atomic.Uint64),
		log_file:     log_file,
		err_log_file: err_file,
		journal:      journal,
	}, nil

}

func (e *Execution) getDestPath(dir string, fileName string) (string, error) {
	dpath := filepath.Join(dir, fileName)
	dpath, err := filepath.Abs(dpath)
	if err != nil {
		return "", err
	}

	destPath, err := file_operations.GetDestPath(dpath)
	if err != nil {
		return "", err
	}

	return destPath, nil
}

func (e *Execution) logCopyOperation(srcPath string, destPath string, opID uint64) error {
	return e.journal.LogCopyOperation(srcPath, destPath, opID, e.log_file)
}

func (e *Execution) logTrashOperation(srcPath string, destPath string, opID uint64) error {
	return e.journal.LogTrashOperation(srcPath, destPath, opID, e.log_file)
}

func (e *Execution) logCopyErrorOperation(srcPath string, destPath string, opID uint64, err error) error {
	return e.journal.LogErrorOperation(srcPath, destPath, opID, logger.Copy, err, e.err_log_file)
}

func (e *Execution) logTrashErrorOperation(srcPath string, destPath string, opID uint64, err error) error {
	return e.journal.LogErrorOperation(srcPath, destPath, opID, logger.Trash, err, e.err_log_file)
}

func (e *Execution) logCommit(opID uint64) error {
	return e.journal.LogCommit(opID, e.log_file)
}

func (e *Execution) executeCopyOperation(srcPath string, destPath string, operationID uint64) (error, error) {
	err := e.logCopyOperation(srcPath, destPath, operationID)
	if err != nil {
		return err, nil
	}

	err = file_operations.CopyFileToDestinationPath(srcPath, destPath)
	if err != nil {
		_ = e.logCopyErrorOperation(srcPath, destPath, operationID, err)
		return nil, err
	}

	err = e.logCommit(operationID)
	return err, nil
}

func (e *Execution) executeTrashOperation(srcPath string, destPath string, operationID uint64) (error, error) {
	err := e.logTrashOperation(srcPath, destPath, operationID)
	if err != nil {
		return err, nil
	}

	err = file_operations.MoveFileToTrash(srcPath, destPath)
	if err != nil {
		_ = e.logTrashErrorOperation(srcPath, destPath, operationID, err)
		return nil, err
	}

	err = e.logCommit(operationID)
	return err, nil
}

func (e *Execution) execute(ctx context.Context, action domain.Action) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	copyError := false
	srcPath, err := filepath.Abs(action.SrcPath)
	if err != nil {
		return err
	}

	for _, dir := range action.DestPaths {
		destPath, err := e.getDestPath(dir, action.FileName)
		if err != nil {
			copyError = true
			e.res.IncrementError()
			continue
		}

		currOpID := e.operationID.Add(1)

		logError, operationError := e.executeCopyOperation(srcPath, destPath, currOpID)
		if logError != nil {
			return logError
		}

		if operationError != nil {
			copyError = true
			e.res.IncrementError()
			continue
		}

		e.res.IncrementSuccessful()
	}

	if action.ToDelete && !copyError {
		destPath, err := e.getDestPath(e.trashPath, action.FileName)
		if err != nil {
			copyError = true
			e.res.IncrementError()
			// log error and return nil so that the go worker won't stop
			return nil
		}

		currOpID := e.operationID.Add(1)

		logError, operationError := e.executeTrashOperation(srcPath, destPath, currOpID)
		if logError != nil {
			return logError
		}

		if operationError != nil {
			copyError = true
			e.res.IncrementError()
		}

		e.res.IncrementSuccessful()
	}

	return nil
}

func (e *Execution) Execute(pctx context.Context, numWorkers int) (*domain.RunRes, error) {
	g, ctx := errgroup.WithContext(pctx)
	g.SetLimit(numWorkers)

	for _, action := range e.actions {

		g.Go(func() error {
			return e.execute(ctx, action)
		})

	}

	err := g.Wait()

	return e.res, err
}
