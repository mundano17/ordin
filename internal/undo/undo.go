package undo

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"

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

	logCh := make(chan undoLog, 64)
	done := make(chan struct{})
	go reportUndoLog(logCh, done)
	defer func() {
		close(logCh)
		<-done
	}()

	reserved := make(map[string]struct{})
	var reservedMu sync.Mutex
	unrestoredDeletes := make(map[string]struct{})
	var deleteMu sync.Mutex
	trashDirs := make(map[string]struct{})
	var wg sync.WaitGroup

	for _, entry := range entries {
		switch entry.Operation {
		case manifest.Move:
			wg.Go(func() {
				logCh <- undoEntry(entry.SrcPath, entry.DestPath, entry.Size, entry.Modtime, reserved, &reservedMu, manifest.Move)
			})

		case manifest.Delete:
			trashDir := filepath.Join(filepath.Dir(entry.SrcPath), ".ordin-trash-"+sessionID)
			trashPath := filepath.Join(trashDir, filepath.Base(entry.SrcPath))
			trashDirs[trashDir] = struct{}{}
			wg.Go(func() {
				res := undoEntry(entry.SrcPath, trashPath, entry.Size, entry.Modtime, reserved, &reservedMu, manifest.Delete)
				if res.Error != nil {
					deleteMu.Lock()
					unrestoredDeletes[entry.SrcPath] = struct{}{}
					deleteMu.Unlock()
				}
				logCh <- res
			})
		}
	}
	wg.Wait()

	for _, entry := range entries {
		if entry.Operation != manifest.Copy {
			continue
		}
		if _, blocked := unrestoredDeletes[entry.SrcPath]; blocked {
			logCh <- undoLog{
				srcPath: entry.DestPath,
				Error:   fmt.Errorf("skip copy %s: source %s could not be restored", entry.DestPath, entry.SrcPath),
			}
			continue
		}
		logCh <- undoCopy(entry)
	}

	for trashDir := range trashDirs {
		if err := os.Remove(trashDir); err != nil && !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "could not remove trash dir %s: %v\n", trashDir, err)
		}
	}

	if err := os.Rename(logPath, logPath+".undo"); err != nil {
		return err
	}

	return nil
}

func reportUndoLog(logCh <-chan undoLog, done chan<- struct{}) {
	defer close(done)
	for res := range logCh {
		if res.Error != nil {
			fmt.Fprintln(os.Stderr, res.Error)
			continue
		}
		if res.targetPath != "" && res.targetPath != res.srcPath {
			fmt.Fprintf(os.Stderr, "conflict on %s: restored to %s\n", res.srcPath, res.targetPath)
		}
	}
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
