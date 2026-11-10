package rules

import (
	"encoding/json"
	"os"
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

func getFileWriter(path string) (*os.File, error) {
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
