package run

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	manifest "ordin/internal/manifest"
	"ordin/internal/planner"

	"golang.org/x/sync/errgroup"
)

func buildEntries(actionMap map[string]*planner.Action) ([]manifest.Entry, error) {
	var counter int64
	entries := make([]manifest.Entry, 0)
	reserved := make(map[string]struct{})
	actions := flattenMapToAction(actionMap)

	for _, row := range actions {
		srcPath := row.SrcPath
		srcAbs, err := filepath.Abs(srcPath)
		if err != nil {
			return nil, err
		}
		srcInfo, err := os.Stat(srcAbs)
		if err != nil {
			return nil, err
		}
		size := srcInfo.Size()
		mtime := srcInfo.ModTime()

		isSingleMove := len(row.DestPaths) == 1 && row.ToDelete
		shouldDelete := row.ToDelete && !isSingleMove

		op := manifest.Copy
		if isSingleMove {
			op = manifest.Move
		}

		for _, dir := range row.DestPaths {
			absDir, err := filepath.Abs(dir)
			if err != nil {
				return nil, err
			}
			candidate := createDestPath(0, absDir, srcAbs)
			if candidate == srcAbs {
				shouldDelete = false
				continue
			}

			destPath, skip, err := resolveDestPaths(absDir, srcAbs, srcInfo, reserved)
			if err != nil {
				return nil, err
			}
			if skip {
				continue
			}

			entries = append(entries, manifest.Entry{
				SrcPath:     srcAbs,
				DestPath:    destPath,
				Operation:   op,
				Size:        size,
				OperationID: counter,
				Modtime:     mtime,
			})
			counter++
		}

		if shouldDelete {
			entries = append(entries, manifest.Entry{
				SrcPath:     srcAbs,
				DestPath:    "",
				Operation:   manifest.Delete,
				Size:        size,
				OperationID: counter,
				Modtime:     mtime,
			})
			counter++
		}
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("no actions to perform")
	}

	return entries, nil
}

func worker(ctx context.Context, srcPath string, destPath string, singleMove bool, sessionID string, mtime time.Time) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	if singleMove {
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

	reader, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer reader.Close()

	path, err := createTempDestPath(destPath, sessionID)
	if err != nil {
		return err
	}

	writer, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}

	_, err = io.Copy(writer, reader)
	if err != nil {
		_ = writer.Close()
		_ = os.Remove(path)
		return err
	}

	if err := writer.Close(); err != nil {
		_ = os.Remove(path)
		return err
	}

	if err := os.Chtimes(path, mtime, mtime); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}

func createTempDestPath(destPath string, sessionID string) (string, error) {
	dir := filepath.Join(filepath.Dir(destPath), ".ordin-temp-"+sessionID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, filepath.Base(destPath)), nil
}

func Run(actionMap map[string]*planner.Action, ctx context.Context, numWorkers int) error {
	if numWorkers <= 0 {
		numWorkers = 4
	}

	entries, err := buildEntries(actionMap)
	if err != nil {
		return err
	}

	sessionID, err := makeSessionAndLogEntries(entries)
	if err != nil {
		return err
	}

	copyDestDirs := make(map[string][]string)
	syncDirs := make(map[string]struct{})

	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(numWorkers)
	for _, entry := range entries {
		destDir := filepath.Dir(entry.DestPath)
		srcDir := filepath.Dir(entry.SrcPath)

		switch entry.Operation {
		case manifest.Move:
			syncDirs[destDir] = struct{}{}
			syncDirs[srcDir] = struct{}{}
		case manifest.Delete:
			syncDirs[srcDir] = struct{}{}
			continue
		case manifest.Copy:
			copyDestDirs[destDir] = append(copyDestDirs[destDir], entry.DestPath)
		}

		g.Go(func() error {
			return worker(gCtx, entry.SrcPath, entry.DestPath, entry.Operation == manifest.Move, sessionID, entry.Modtime)
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}

	if err := copyTempFilesIntoDir(copyDestDirs, sessionID); err != nil {
		return err
	}

	if err := deleteSrcFiles(entries, sessionID, syncDirs); err != nil {
		return err
	}

	for dir := range syncDirs {
		if err := syncDir(dir); err != nil {
			return err
		}
	}

	return nil
}

func deleteSrcFiles(entries []manifest.Entry, sessionID string, syncDirs map[string]struct{}) error {
	for _, entry := range entries {
		if entry.Operation == manifest.Delete {
			trashDir := filepath.Join(filepath.Dir(entry.SrcPath), ".ordin-trash-"+sessionID)
			if err := os.MkdirAll(trashDir, 0o750); err != nil {
				return err
			}
			syncDirs[trashDir] = struct{}{}
			tmpPath := filepath.Join(trashDir, filepath.Base(entry.SrcPath))
			if err := os.Rename(entry.SrcPath, tmpPath); err != nil {
				return err
			}
		}
	}

	return nil
}

func copyTempFilesIntoDir(copyDestDirs map[string][]string, sessionID string) error {
	for dir, paths := range copyDestDirs {
		tempDir := filepath.Join(dir, ".ordin-temp-"+sessionID)
		for _, path := range paths {
			base := filepath.Base(path)
			oldPath := filepath.Join(tempDir, base)
			if err := os.Rename(oldPath, path); err != nil {
				return err
			}
		}
		if err := syncDir(dir); err != nil {
			return err
		}
		if err := os.Remove(tempDir); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}

	return nil
}

func makeSessionAndLogEntries(entries []manifest.Entry) (string, error) {
	ns := time.Now().UnixNano()
	sessionID := strconv.FormatInt(ns, 10)
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	logPath := filepath.Join(config, "ordin", sessionID, "log.ndjson")
	if err := os.MkdirAll(filepath.Dir(logPath), 0o750); err != nil {
		return "", err
	}
	if err := manifest.WriteEntries(entries, logPath); err != nil {
		return "", err
	}
	return sessionID, nil
}

func syncDir(path string) error {
	d, err := os.Open(path)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
