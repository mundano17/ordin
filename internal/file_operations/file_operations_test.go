package file_operations_test

import (
	"ordin/internal/file_operations"
	"os"
	"path/filepath"
	"testing"
)

func TestGetDestPathBase(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "destFile")

	destPath, err := file_operations.GetDestPath(basePath)
	if err != nil {
		t.Fatalf("GetDestPath failed: %v", err)
	}

	if destPath != basePath {
		t.Fatalf("Expected filePath: %s, got %s", basePath, destPath)
	}
}

func TestGetDestPathCounter(t *testing.T) {
	dir := t.TempDir()

	destPath := filepath.Join(dir, "destFile")
	basePath := destPath
	_, err := os.Create(destPath)
	if err != nil {
		t.Fatalf("file creation failed: %v", err)
	}

	destPath = filepath.Join(dir, "destFile_001")
	_, err = os.Create(destPath)
	if err != nil {
		t.Fatalf("file creation failed: %v", err)
	}

	destPath = filepath.Join(dir, "destFile_002")
	_, err = os.Create(destPath)
	if err != nil {
		t.Fatalf("file creation failed: %v", err)
	}

	destPath, err = file_operations.GetDestPath(basePath)

	if err != nil {
		t.Fatalf("GetDestPath failed: %v", err)
	}

	expectedPath := filepath.Join(dir, "destFile_003")

	if destPath != expectedPath {
		t.Fatalf("Expected filePath: %s, got %s", expectedPath, destPath)
	}
}

func TestCopyFileToDestinationPath(t *testing.T) {
	tests := []struct {
		name    string
		srcPath string
		wantErr bool
	}{
		{
			name:    "missing srcPath",
			srcPath: "",
			wantErr: true,
		},
		{
			name:    "successful copy",
			srcPath: "srcPath",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			destPath := filepath.Join(dir, "destPath")
			if tt.srcPath == "" {

				got := file_operations.CopyFileToDestinationPath(tt.srcPath, destPath)
				if got != nil != tt.wantErr {
					t.Errorf("got %v, want %v", got, tt.wantErr)
				}
				return
			}

			srcPath := filepath.Join(dir, tt.srcPath)
			_, err := os.Create(srcPath)
			if err != nil {
				t.Errorf("file creation failed %v", err)
			}

			got := file_operations.CopyFileToDestinationPath(srcPath, destPath)
			if got != nil != tt.wantErr {
				t.Errorf("got %v, want %v", got, tt.wantErr)
			}

			_, err = os.Open(destPath)
			if err != nil {
				t.Errorf("Opening file failed %v", err)
			}

		})
	}
}
