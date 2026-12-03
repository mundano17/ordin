package logger_test

import (
	"encoding/json"
	"errors"
	"ordin/internal/logger"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func constructTestLogger(t *testing.T) *logger.Journal {
	t.Helper()

	dir := t.TempDir()

	logFile, err := os.Create(filepath.Join(dir, "log.ndjson"))
	if err != nil {
		t.Fatalf("log file creation failed: %v", err)
	}

	errFile, err := os.Create(filepath.Join(dir, "err_log.ndjson"))
	if err != nil {
		t.Fatalf("err log file creation failed: %v", err)
	}

	t.Cleanup(func() {
		logFile.Close()
		errFile.Close()
	})

	return &logger.Journal{
		File:     logFile,
		Err_File: errFile,
	}
}

func TestJournal_LogErrorOperation(t *testing.T) {
	tests := []struct {
		name    string
		action  logger.ActionType
		wantErr bool
	}{
		{
			name:    "copy operation",
			action:  logger.Copy,
			wantErr: false,
		},
		{
			name:    "trash operation",
			action:  logger.Trash,
			wantErr: false,
		},
	}

	srcPath := "srcpath"
	destPath := "destpath"
	operationID := new(atomic.Uint64)
	terr := errors.New("test err")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			w := constructTestLogger(t)

			wantID := operationID.Add(1)
			gotErr := w.LogErrorOperation(srcPath, destPath, wantID, tt.action, terr)
			if (gotErr != nil) != tt.wantErr {
				t.Errorf("LogErrorOperation() failed: %v", gotErr)
				return
			}

			data, err := os.ReadFile(w.Err_File.Name())
			if err != nil {
				t.Fatalf("failed to read err log file: %v", err)
			}

			var errLogJSON logger.ErrorLog
			if err := json.Unmarshal(data, &errLogJSON); err != nil {
				t.Fatalf("failed to unmarshal NDJSON line %q: %v", string(data), err)
			}

			checkErrLog(t, errLogJSON, wantID, srcPath, destPath, tt.action, terr)

			logFile, err := os.ReadFile(w.File.Name())
			if err != nil {
				t.Fatalf("failed to read normal log file: %v", err)
			}
			if len(logFile) != 0 {
				t.Errorf("expected normal log file to be empty, got %q", string(logFile))
			}
		})
	}
}

func checkErrLog(t *testing.T, errLogJSON logger.ErrorLog, wantID uint64, srcPath string, destPath string, action logger.ActionType, terr error) {

	t.Helper()

	if errLogJSON.OperationID != wantID {
		t.Errorf("OperationID = %d, want %d", errLogJSON.OperationID, wantID)
	}
	if errLogJSON.SrcPath != srcPath {
		t.Errorf("SrcPath = %q, want %q", errLogJSON.SrcPath, srcPath)
	}
	if errLogJSON.DestPath != destPath {
		t.Errorf("DestPath = %q, want %q", errLogJSON.DestPath, destPath)
	}
	if errLogJSON.Action != action {
		t.Errorf("Action = %v, want %v", errLogJSON.Action, action)
	}
	if errLogJSON.Error != terr.Error() {
		t.Errorf("Err = %q, want %q", errLogJSON.Error, terr.Error())
	}
}

func checkNormalLog(t *testing.T, logJSON logger.OperationLog, wantID uint64, srcPath string, destPath string, action logger.ActionType) {

	t.Helper()

	if logJSON.OperationID != wantID {
		t.Errorf("OperationID = %d, want %d", logJSON.OperationID, wantID)
	}
	if logJSON.SrcPath != srcPath {
		t.Errorf("SrcPath = %q, want %q", logJSON.SrcPath, srcPath)
	}
	if logJSON.DestPath != destPath {
		t.Errorf("DestPath = %q, want %q", logJSON.DestPath, destPath)
	}
	if logJSON.Action != action {
		t.Errorf("Action = %d, want %d", logJSON.Action, action)
	}
}

func TestJournal_LogCommit(t *testing.T) {
	w := constructTestLogger(t)
	operationID := new(atomic.Uint64)
	wantID := operationID.Add(1)

	gotErr := w.LogCommit(wantID)
	if gotErr != nil {
		t.Errorf("LogCommit() failed: %v", gotErr)
		return
	}

	data, err := os.ReadFile(w.File.Name())
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	var logJSON logger.OperationCommit

	if err := json.Unmarshal(data, &logJSON); err != nil {
		t.Fatalf("failed to unmarshal NDJSON line %q: %v", string(data), err)
	}

	if logJSON.OperationID != wantID {
		t.Fatalf("operationID is not equal to wantID, %v, %v", operationID, wantID)
	}

	errLogFile, err := os.ReadFile(w.Err_File.Name())
	if err != nil {
		t.Fatalf("failed to read err log file: %v", err)
	}

	if len(errLogFile) != 0 {
		t.Errorf("expected err log file to be empty, got %q", string(errLogFile))
	}
}

func TestJournal_LogCopyOperation(t *testing.T) {
	operationID := new(atomic.Uint64)
	wantID := operationID.Add(1)
	w := constructTestLogger(t)

	srcPath := "srcPath"
	destPath := "destPath"

	gotErr := w.LogCopyOperation(srcPath, destPath, wantID)
	if gotErr != nil {
		t.Errorf("LogCopyOperation() failed: %v", gotErr)
		return
	}

	data, err := os.ReadFile(w.File.Name())
	if err != nil {
		t.Fatalf("failed to read err log file: %v", err)
	}

	var operationLog logger.OperationLog
	if err := json.Unmarshal(data, &operationLog); err != nil {
		t.Fatalf("failed to unmarshal NDJSON line %q: %v", string(data), err)
	}

	checkNormalLog(t, operationLog, wantID, srcPath, destPath, logger.Copy)

	errLogFile, err := os.ReadFile(w.Err_File.Name())
	if err != nil {
		t.Fatalf("failed to read err log file: %v", err)
	}

	if len(errLogFile) != 0 {
		t.Errorf("expected err log file to be empty, got %q", string(errLogFile))
	}
}

func TestJournal_LogTrashOperation(t *testing.T) {
	operationID := new(atomic.Uint64)
	wantID := operationID.Add(1)
	w := constructTestLogger(t)

	srcPath := "srcPath"
	destPath := "destPath"

	gotErr := w.LogTrashOperation(srcPath, destPath, wantID)
	if gotErr != nil {
		t.Errorf("LogCopyOperation() failed: %v", gotErr)
		return
	}

	data, err := os.ReadFile(w.File.Name())
	if err != nil {
		t.Fatalf("failed to read err log file: %v", err)
	}

	var operationLog logger.OperationLog
	if err := json.Unmarshal(data, &operationLog); err != nil {
		t.Fatalf("failed to unmarshal NDJSON line %q: %v", string(data), err)
	}

	checkNormalLog(t, operationLog, wantID, srcPath, destPath, logger.Trash)

	errLogFile, err := os.ReadFile(w.Err_File.Name())
	if err != nil {
		t.Fatalf("failed to read err log file: %v", err)
	}

	if len(errLogFile) != 0 {
		t.Errorf("expected err log file to be empty, got %q", string(errLogFile))
	}
}
