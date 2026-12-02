package logger

import (
	"encoding/json"
	"os"
	"sync"
)

type ActionType int

const (
	Copy ActionType = iota
	Trash
)

type LogType int

const (
	OperationBegin LogType = iota
	OperationCommitted
)

type OperationLog struct {
	LogType     LogType
	OperationID uint64
	SrcPath     string
	DestPath    string
	Action      ActionType
}

type OperationCommit struct {
	LogType     LogType
	OperationID uint64
}

type ErrorLog struct {
	LogType     LogType
	OperationID uint64
	SrcPath     string
	DestPath    string
	Action      ActionType
	Error       string
}

func GetFileWriter(path string) (*os.File, error) {
	return os.OpenFile(
		path,
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0o644,
	)
}

type Log interface {
	OperationCommit | OperationLog | ErrorLog
}

func SaveLog[T Log](file *os.File, entry T) error {
	encoder := json.NewEncoder(file)
	err := encoder.Encode(entry)
	if err != nil {
		return err
	}
	return file.Sync()
}

type Journal struct {
	Mu      sync.Mutex
	Path    string
	ErrPath string
}

func (w *Journal) LogErrorOperation(srcPath string, destPath string, operationID uint64, action ActionType, err error, file *os.File) error {
	w.Mu.Lock()
	defer w.Mu.Unlock()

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

func (w *Journal) LogCommit(operationID uint64, file *os.File) error {
	w.Mu.Lock()
	defer w.Mu.Unlock()

	commitLog := OperationCommit{LogType: OperationCommitted, OperationID: operationID}

	return SaveLog(file, commitLog)
}

func (w *Journal) LogCopyOperation(srcPath string, destPath string, operationID uint64, file *os.File) error {
	w.Mu.Lock()
	defer w.Mu.Unlock()

	oplog := OperationLog{
		LogType:     OperationBegin,
		OperationID: operationID,
		SrcPath:     srcPath,
		DestPath:    destPath,
		Action:      Copy,
	}

	return SaveLog(file, oplog)
}

func (w *Journal) LogTrashOperation(srcPath string, destPath string, operationID uint64, file *os.File) error {
	w.Mu.Lock()
	defer w.Mu.Unlock()

	oplog := OperationLog{
		LogType:     OperationBegin,
		OperationID: operationID,
		SrcPath:     srcPath,
		DestPath:    destPath,
		Action:      Trash,
	}

	return SaveLog(file, oplog)
}

