package run

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	manifest "ordin/internal/manifest"
	"ordin/internal/planner"

	"golang.org/x/sync/errgroup"
)

func build(actionMap map[string]*planner.Action, logPath string) ([]manifest.Entry, error) {
	var counter int64
	entries := make([]manifest.Entry, 0)
	reserved := make(map[string]struct{})
	actions := flattenMapToAction(actionMap)

	for _, row := range actions {
		srcPath := row.SrcPath
		srcInfo, err := os.Stat(srcPath)
		if err != nil {
			return nil, err
		}
		size := srcInfo.Size()
		mtime := srcInfo.ModTime()

		isSingleMove := len(row.DestPaths) == 1 && row.ToDelete
		shouldDelete := row.ToDelete

		for _, dir := range row.DestPaths {
			destPath, skip, err := resolveDestPaths(dir, srcPath, srcInfo, reserved)
			if err != nil {
				return nil, err
			}
			if skip {
				continue
			}

			op := manifest.Copy
			if isSingleMove {
				op = manifest.Move
				shouldDelete = false
			}

			entries = append(entries, manifest.Entry{
				SrcPath:     srcPath,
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
				SrcPath:     srcPath,
				DestPath:    "",
				Operation:   manifest.Delete,
				Size:        size,
				OperationID: counter,
				Modtime:     mtime,
			})
			counter++
		}
	}

	if err := manifest.WriteEntries(entries, logPath); err != nil {
		return nil, err
	}
	return entries, nil
}

func worker(ctx context.Context, srcPath string, destPath string, singleMove bool, sessionID string, mtime time.Time) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	if singleMove {
		return os.Rename(srcPath, destPath)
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
		return err
	}

	if err := writer.Close(); err != nil {
		return err
	}

	if err := os.Chtimes(path, mtime, mtime); err != nil {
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

func Run(actionMap map[string]*planner.Action, ctx context.Context) error {
	ns := time.Now().UnixNano()
	sessionID := strconv.FormatInt(ns, 10)

	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	logPath := filepath.Join(config, "ordin", sessionID, "log.ndjson")
	if err := os.MkdirAll(filepath.Dir(logPath), 0o750); err != nil {
		return err
	}

	entries, err := build(actionMap, logPath)
	if err != nil {
		return err
	}

	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(6)
	copyDestDirs := make(map[string][]string)
	syncDirs := make(map[string]struct{})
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
			if _, ok := copyDestDirs[destDir]; !ok {
				copyDestDirs[destDir] = make([]string, 0)
			}
			copyDestDirs[destDir] = append(copyDestDirs[destDir], entry.DestPath)
		}

		g.Go(func() error {
			return worker(gCtx, entry.SrcPath, entry.DestPath, entry.Operation == manifest.Move, sessionID, entry.Modtime)
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}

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
		_ = os.Remove(tempDir)
	}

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

	for dir := range syncDirs {
		if err := syncDir(dir); err != nil {
			return err
		}
	}

	return nil
}

func syncDir(path string) error {
	d, err := os.Open(path)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
