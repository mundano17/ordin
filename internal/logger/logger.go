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

type Journal struct {
	Mu       sync.Mutex
	File     *os.File
	Err_File *os.File
}

func saveLog[T Log](entry T, file *os.File) error {
	encoder := json.NewEncoder(file)
	err := encoder.Encode(entry)
	if err != nil {
		return err
	}
	return file.Sync()
}

func (w *Journal) LogErrorOperation(srcPath string, destPath string, operationID uint64, action ActionType, err error) error {
	w.Mu.Lock()
	defer w.Mu.Unlock()

	opLog := ErrorLog{
		LogType:     OperationBegin,
		OperationID: operationID,
		SrcPath:     srcPath,
		DestPath:    destPath,
		Action:      action,
		Error:       err.Error(),
	}

	return saveLog(opLog, w.Err_File)
}

func (w *Journal) LogCommit(operationID uint64) error {
	w.Mu.Lock()
	defer w.Mu.Unlock()

	commitLog := OperationCommit{LogType: OperationCommitted, OperationID: operationID}

	return saveLog(commitLog, w.File)
}

func (w *Journal) LogCopyOperation(srcPath string, destPath string, operationID uint64) error {
	w.Mu.Lock()
	defer w.Mu.Unlock()

	opLog := OperationLog{
		LogType:     OperationBegin,
		OperationID: operationID,
		SrcPath:     srcPath,
		DestPath:    destPath,
		Action:      Copy,
	}

	return saveLog(opLog, w.File)
}

func (w *Journal) LogTrashOperation(srcPath string, destPath string, operationID uint64) error {
	w.Mu.Lock()
	defer w.Mu.Unlock()

	opLog := OperationLog{
		LogType:     OperationBegin,
		OperationID: operationID,
		SrcPath:     srcPath,
		DestPath:    destPath,
		Action:      Trash,
	}
	return saveLog(opLog, w.File)
}
