package run

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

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
			reserved[candidate] = struct{}{}
			return candidate, true, nil
		}
	}
}
