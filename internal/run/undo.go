package run

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	manifest "ordin/internal/manifest"
)

func Undo() error {
	config, sessionID, err := getSessionDir()
	if err != nil {
		return err
	}

	logPath := filepath.Join(config, "ordin", sessionID, "log.ndjson")
	entries, err := manifest.ReadEntries(logPath)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		switch entry.Operation {
		case manifest.Move:
			srcFileExists, err := checkIfFileExists(entry.SrcPath)
			if err != nil {
				return err
			}

			destFileExists, err := checkIfFileExists(entry.DestPath)
			if err != nil {
				return err
			}

			if srcFileExists && destFileExists {
				if err := os.Remove(entry.DestPath); err != nil {
					return err
				}
			}

			if !srcFileExists && destFileExists {
				err := os.Rename(entry.DestPath, entry.SrcPath)
				if err != nil {
					if !errors.Is(err, syscall.EXDEV) {
						return err
					}
					if err := copyFile(entry.DestPath, entry.SrcPath, entry.Modtime); err != nil {
						return err
					}
					if err := os.Remove(entry.DestPath); err != nil {
						return err
					}
				}
			}

		case manifest.Delete:
			trashDir := filepath.Join(filepath.Dir(entry.SrcPath), ".ordin-trash-"+sessionID)
			tmpPath := filepath.Join(trashDir, filepath.Base(entry.SrcPath))
			exists, err := checkIfFileExists(tmpPath)
			if err != nil {
				return err
			}
			if !exists {
				continue
			}
			if err := os.Rename(tmpPath, entry.SrcPath); err != nil {
				return err
			}
		}
	}

	for _, entry := range entries {
		if entry.Operation == manifest.Copy {
			exists, err := checkIfFileExists(entry.DestPath)
			if err != nil {
				return err
			}
			if exists {
				if err := os.Remove(entry.DestPath); err != nil {
					return err
				}
			}
		}
	}

	if err := os.Rename(logPath, logPath+".undo"); err != nil {
		return err
	}

	return nil
}

func copyFile(srcPath, destPath string, mtime time.Time) error {
	reader, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer reader.Close()

	writer, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}

	_, err = io.Copy(writer, reader)
	if err != nil {
		_ = writer.Close()
		return err
	}

	if err := writer.Close(); err != nil {
		return err
	}

	if err := os.Chtimes(destPath, mtime, mtime); err != nil {
		return err
	}
	return nil
}

func checkIfFileExists(filePath string) (bool, error) {
	_, err := os.Stat(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func getSessionDir() (string, string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", "", err
	}
	ordinDir := filepath.Join(config, "ordin")
	dirs, err := os.ReadDir(ordinDir)
	if err != nil {
		return "", "", err
	}

	if len(dirs) == 0 {
		return "", "", errors.New("no session directories found")
	}

	slices.Reverse(dirs)
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		path := filepath.Join(ordinDir, dir.Name(), "log.ndjson")
		exists, err := checkIfFileExists(path)
		if err != nil {
			return "", "", err
		}
		if exists {
			return config, dir.Name(), nil
		}
	}

	return "", "", errors.New("no valid log file found")
}
