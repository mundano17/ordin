package logger_test

import (
	"ordin/internal/logger"
	"os"
	"testing"
)

func TestJournal_LogErrorOperation(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		srcPath     string
		destPath    string
		operationID uint64
		action      logger.ActionType
		err         error
		file        *os.File
		wantErr     bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var w logger.Journal
			gotErr := w.LogErrorOperation(tt.srcPath, tt.destPath, tt.operationID, tt.action, tt.err, tt.file)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("LogErrorOperation() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("LogErrorOperation() succeeded unexpectedly")
			}
		})
	}
}

func TestJournal_LogCommit(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		operationID uint64
		file        *os.File
		wantErr     bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var w logger.Journal
			gotErr := w.LogCommit(tt.operationID, tt.file)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("LogCommit() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("LogCommit() succeeded unexpectedly")
			}
		})
	}
}

func TestJournal_LogCopyOperation(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		srcPath     string
		destPath    string
		operationID uint64
		file        *os.File
		wantErr     bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var w logger.Journal
			gotErr := w.LogCopyOperation(tt.srcPath, tt.destPath, tt.operationID, tt.file)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("LogCopyOperation() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("LogCopyOperation() succeeded unexpectedly")
			}
		})
	}
}

func TestJournal_LogTrashOperation(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		srcPath     string
		destPath    string
		operationID uint64
		file        *os.File
		wantErr     bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var w logger.Journal
			gotErr := w.LogTrashOperation(tt.srcPath, tt.destPath, tt.operationID, tt.file)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("LogTrashOperation() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("LogTrashOperation() succeeded unexpectedly")
			}
		})
	}
}
