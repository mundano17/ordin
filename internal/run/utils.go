package run

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"ordin/internal/planner"
)

func flattenSet(set map[string]struct{}) []string {
	result := make([]string, 0, len(set))
	for key := range set {
		result = append(result, key)
	}
	slices.Sort(result)
	return result
}

type Action struct {
	FileName  string
	SrcPath   string
	ToDelete  bool
	DestPaths []string
}

func flattenMapToAction(actions map[string]*planner.Action) []Action {
	result := make([]Action, 0, len(actions))
	for _, val := range actions {
		act := Action{
			FileName:  val.FileName,
			SrcPath:   val.SrcPath,
			ToDelete:  val.ToDelete,
			DestPaths: flattenSet(val.DestPaths),
		}
		result = append(result, act)
	}
	slices.SortFunc(result, func(a, b Action) int {
		return cmp.Compare(a.SrcPath, b.SrcPath)
	})
	return result
}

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

func resolveDestPaths(destDir, srcPath string, srcInfo fs.FileInfo, reserved map[string]struct{}) (destPath string, skip bool, err error) {
	if candidate := createDestPath(0, destDir, srcPath); candidate == srcPath {
		return candidate, true, nil
	}

	counter := 0
	for {
		candidate := createDestPath(counter, destDir, srcPath)
		counter++

		if _, ok := reserved[candidate]; ok {
			continue
		}

		fileInfo, err := os.Stat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			reserved[candidate] = struct{}{}
			return candidate, false, nil
		}

		if err != nil {
			return "", false, err
		}

		if !fileInfo.IsDir() && fileInfo.Size() == srcInfo.Size() && fileInfo.ModTime().Equal(srcInfo.ModTime()) {
			same, err := sameFileContent(srcPath, candidate)
			if err != nil {
				return "", false, err
			}
			if same {
				reserved[candidate] = struct{}{}
				return candidate, true, nil
			}
		}
	}
}

func sameFileContent(a, b string) (bool, error) {
	hashA, err := fileSHA256(a)
	if err != nil {
		return false, err
	}
	hashB, err := fileSHA256(b)
	if err != nil {
		return false, err
	}
	return hashA == hashB, nil
}

func fileSHA256(path string) ([sha256.Size]byte, error) {
	var zero [sha256.Size]byte
	f, err := os.Open(path)
	if err != nil {
		return zero, err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return zero, err
	}
	var sum [sha256.Size]byte
	h.Sum(sum[:0])
	return sum, nil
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
