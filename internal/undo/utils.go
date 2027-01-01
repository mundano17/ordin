package undo

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	manifest "ordin/internal/manifest"
)

func createDestPath(counter int, destDir string, srcPath string) string {
	if counter == 0 {
		return filepath.Join(destDir, filepath.Base(srcPath))
	} else {
		base := filepath.Base(srcPath)
		ext := filepath.Ext(srcPath)
		stem := strings.TrimSuffix(base, ext)

		if stem != "" {
			fileName := fmt.Sprintf("%s_%03d%s", stem, counter, ext)
			return filepath.Join(destDir, fileName)
		} else {
			fileName := fmt.Sprintf("%s_%03d", ext, counter)
			return filepath.Join(destDir, fileName)
		}
	}
}

func statIfExists(filePath string) (os.FileInfo, bool, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return info, true, nil
}

func checkIfFileExists(filePath string) (bool, error) {
	_, exists, err := statIfExists(filePath)
	return exists, err
}

func copyFile(srcPath, destPath string, mtime time.Time) error {
	reader, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer reader.Close()

	tmp, err := os.CreateTemp(filepath.Dir(destPath), ".ordin-exdev-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()

	if _, err := io.Copy(tmp, reader); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}

	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}

	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	if err := os.Chtimes(tmpPath, mtime, mtime); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func moveFile(srcPath, destPath string, mtime time.Time) error {
	err := os.Rename(srcPath, destPath)
	if err == nil {
		return nil
	}
	if !errors.Is(err, syscall.EXDEV) {
		return err
	}
	if err := copyFile(srcPath, destPath, mtime); err != nil {
		return err
	}
	return os.Remove(srcPath)
}

func nextAvailablePath(targetPath string, reserved map[string]struct{}, mu *sync.Mutex) (string, error) {
	mu.Lock()
	defer mu.Unlock()

	dir := filepath.Dir(targetPath)
	for counter := 1; ; counter++ {
		candidate := createDestPath(counter, dir, targetPath)
		if _, ok := reserved[candidate]; ok {
			continue
		}
		_, err := os.Stat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			reserved[candidate] = struct{}{}
			return candidate, nil
		}
		if err != nil {
			return "", err
		}
	}
}

func matchesEntry(info os.FileInfo, entry manifest.Entry) bool {
	return info.Size() == entry.Size && info.ModTime().Equal(entry.Modtime)
}

type undoLog struct {
	targetPath string
	srcPath    string
	Error      error
}

// operation must be "move" or "delete".
func undoEntry(srcPath, destPath string, size int64, mtime time.Time, reserved map[string]struct{}, reservedMu *sync.Mutex, operation string) undoLog {
	res := undoLog{srcPath: srcPath}

	_, srcExists, err := statIfExists(srcPath)
	if err != nil {
		res.Error = fmt.Errorf("skip %s %s: %w", operation, srcPath, err)
		return res
	}
	destInfo, destExists, err := statIfExists(destPath)
	if err != nil {
		res.Error = fmt.Errorf("skip %s %s: %w", operation, srcPath, err)
		return res
	}

	if !srcExists && !destExists {
		res.Error = fmt.Errorf("skip %s %s: neither src nor dest exists", operation, srcPath)
		return res
	}
	if srcExists && !destExists {
		return res
	}
	if destInfo.Size() != size || !destInfo.ModTime().Equal(mtime) {
		res.Error = fmt.Errorf("skip %s %s: dest %s was modified after run", operation, srcPath, destPath)
		return res
	}

	target := srcPath
	if srcExists {
		alt, err := nextAvailablePath(srcPath, reserved, reservedMu)
		if err != nil {
			res.Error = fmt.Errorf("skip %s %s: %w", operation, srcPath, err)
			return res
		}
		target = alt
	}

	if err := moveFile(destPath, target, mtime); err != nil {
		res.Error = fmt.Errorf("skip %s %s -> %s: %w", operation, destPath, target, err)
		return res
	}

	res.targetPath = target
	return res
}

func undoCopy(entry manifest.Entry) undoLog {
	res := undoLog{srcPath: entry.DestPath}

	info, exists, err := statIfExists(entry.DestPath)
	if err != nil {
		res.Error = fmt.Errorf("skip copy %s: %w", entry.DestPath, err)
		return res
	}
	if !exists {
		return res
	}
	if !matchesEntry(info, entry) {
		res.Error = fmt.Errorf("skip copy %s: file was modified after run", entry.DestPath)
		return res
	}
	src, ok, err := statIfExists(entry.SrcPath)
	if err != nil || !ok || !matchesEntry(src, entry) {
		res.Error = fmt.Errorf("keeping %s: original is missing or changed", entry.DestPath)
		return res
	}
	if err := os.Remove(entry.DestPath); err != nil {
		res.Error = fmt.Errorf("skip copy %s: %w", entry.DestPath, err)
		return res
	}

	res.targetPath = entry.DestPath
	return res
}
