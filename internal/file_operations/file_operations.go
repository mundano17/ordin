package file_operations

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func GetDestPath(basepath string) (string, error) {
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

func CopyFileToDestinationPath(srcPath string, destPath string) error {
	srcFile, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	destFile, err := os.Create(destPath)

	if err != nil {
		destFile.Close()
		return err
	}

	_, err = io.Copy(destFile, srcFile)
	if err != nil {
		destFile.Close()
		return err
	}

	if err := destFile.Sync(); err != nil {
		destFile.Close()
		return err
	}

	return destFile.Close()
}

func MoveFileToTrash(srcPath string, trashpath string) error {
	err := CopyFileToDestinationPath(srcPath, trashpath)
	if err != nil {
		return err
	}

	err = os.Remove(srcPath)
	if err != nil {
		return err
	}

	return nil
}
