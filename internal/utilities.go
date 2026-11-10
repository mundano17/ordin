package rules

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

func getDestPath(basepath string) (string, error) {
	counter := 0
	for {
		path := appendCounter(basepath, counter)

		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			_ = f.Close()
			return path, nil
		}

		if errors.Is(err, os.ErrExist) {
			counter++
			continue
		}
		return "", err

	}
}

func appendCounter(basepath string, counter int) string {
	path := basepath
	if counter != 0 {
		ext := filepath.Ext(basepath)
		path = basepath[:len(basepath)-len(ext)]
		path = fmt.Sprintf("%s_%03d%s", path, counter, ext)
	}

	return path
}

func copyFileToDestinationPath(srcPath string, destPath string) error {
	srcFile, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	destFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, srcFile)
	return err

}

func moveFileToTrash(srcPath string, trashpath string) error {
	err := copyFileToDestinationPath(srcPath, trashpath)
	if err != nil {
		return err
	}

	err = os.Remove(srcPath)
	if err != nil {
		return err
	}

	return nil
}

type WAL struct {
	mu      sync.Mutex
	path    string
	errPath string
}

func (w *WAL) logErrorOperation(srcPath string, destPath string, operationID uint64, action ActionType, err error, file *os.File) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	oplog := ErrorLog{
		LogType:     OperationBegin,
		OperationID: operationID,
		SrcPath:     srcPath,
		DestPath:    destPath,
		Action:      action,
		Error:       err.Error(),
	}

	return SaveLog(file, oplog)
}

func (w *WAL) logCommit(operationID uint64, file *os.File) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	commitLog := OperationCommit{LogType: OperationCommitted, OperationID: operationID}

	return SaveLog(file, commitLog)
}

func (w *WAL) logCopyOperation(srcPath string, destPath string, operationID uint64, file *os.File) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	oplog := OperationLog{
		LogType:     OperationBegin,
		OperationID: operationID,
		SrcPath:     srcPath,
		DestPath:    destPath,
		Action:      Copy,
	}

	return SaveLog(file, oplog)
}

func (w *WAL) logTrashOperation(srcPath string, destPath string, operationID uint64, file *os.File) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	oplog := OperationLog{
		LogType:     OperationBegin,
		OperationID: operationID,
		SrcPath:     srcPath,
		DestPath:    destPath,
		Action:      Trash,
	}

	return SaveLog(file, oplog)
}
