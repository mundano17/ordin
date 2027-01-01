package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ordin/internal/run"
)

func TestRun(t *testing.T) {
	cfgDir := t.TempDir()
	// if not on linux pls change the below ENV_VAR to something better suited for your OS
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	setupRes := setup(t)

	if err := run.Run(plan(t, setupRes), context.Background(), 6); err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	assertFile(t, filepath.Join(setupRes.destCopy, "only-copy.txt"), setupRes.contents["only-copy.txt"])
	assertFile(t, filepath.Join(setupRes.destMove, "single-move.txt"), "different content")
	assertFile(t, filepath.Join(setupRes.destMove, "single-move_001.txt"), setupRes.contents["single-move.txt"])
	assertFile(t, filepath.Join(setupRes.destMove, "multidest-move.txt"), setupRes.contents["multidest-move.txt"])
	assertFile(t, filepath.Join(setupRes.destMoveSecond, "multidest-move.txt"), setupRes.contents["multidest-move.txt"])
	assertFile(t, filepath.Join(setupRes.destCopy, "multidest-copy-delete.txt"), setupRes.contents["multidest-copy-delete.txt"])
	assertFile(t, filepath.Join(setupRes.destCopySecond, "multidest-copy-delete.txt"), setupRes.contents["multidest-copy-delete.txt"])
	assertFile(t, filepath.Join(setupRes.destCopyAndDelete, "copy-delete.txt"), setupRes.contents["copy-delete.txt"])
	assertFile(t, filepath.Join(setupRes.destMove, "preexisting.txt"), "keep this file")

	for _, name := range []string{"only-copy.txt", "self-move.txt", "self-copy.txt"} {
		assertSource(t, name, true, setupRes)
	}

	for _, name := range []string{
		"single-move.txt",
		"multidest-move.txt",
		"multidest-copy-delete.txt",
		"copy-delete.txt",
		"only-delete.txt",
	} {
		assertSource(t, name, false, setupRes)
	}

	trashDirs := make([]string, 0)
	if err := filepath.WalkDir(setupRes.workDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && strings.HasPrefix(d.Name(), ".ordin-trash-") {
			trashDirs = append(trashDirs, path)
			return filepath.SkipDir
		}
		return nil
	}); err != nil {
		t.Fatalf("walk working directory for trash: %v", err)
	}
	if len(trashDirs) != 1 {
		t.Fatalf("found %d trash directories, want 1", len(trashDirs))
	}
	trashEntries, err := os.ReadDir(trashDirs[0])
	if err != nil {
		t.Fatalf("read trash directory: %v", err)
	}
	trashNames := make([]string, 0, len(trashEntries))
	for _, entry := range trashEntries {
		trashNames = append(trashNames, entry.Name())
	}
	slices.Sort(trashNames)
	wantTrashNames := []string{"multidest-copy-delete.txt", "multidest-move.txt", "only-delete.txt"}
	if !slices.Equal(trashNames, wantTrashNames) {
		t.Errorf("trash dir contains %v, want %v", trashNames, wantTrashNames)
	}
	for _, name := range wantTrashNames {
		assertFile(t, filepath.Join(trashDirs[0], name), setupRes.contents[name])
	}

	for _, root := range []string{
		setupRes.workDir,
		setupRes.destMove,
		setupRes.destMoveSecond,
		setupRes.destCopy,
		setupRes.destCopySecond,
		setupRes.destCopyAndDelete,
	} {
		if err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && strings.HasPrefix(d.Name(), ".ordin-temp-") {
				t.Errorf("temporary directory remains: %s", path)
				return filepath.SkipDir
			}
			return nil
		}); err != nil {
			t.Errorf("walk %s for temporary directories: %v", root, err)
		}
	}

	ordinConfig := filepath.Join(cfgDir, "ordin")
	sessions, err := os.ReadDir(ordinConfig)
	if err != nil {
		t.Fatalf("read config directory: %v", err)
	}
	if len(sessions) != 1 || !sessions[0].IsDir() {
		t.Fatalf("config contains %d session directories, want 1", len(sessions))
	}
	logPath := filepath.Join(ordinConfig, sessions[0].Name(), "log.ndjson")
	if info, err := os.Stat(logPath); err != nil || info.Size() == 0 {
		t.Fatalf("expected non-empty log file at %s, stat info=%v err=%v", logPath, info, err)
	}

	if err := run.Run(plan(t, setupRes), context.Background(), 6); err == nil || err.Error() != "no actions to perform" {
		t.Errorf("second Run() error = %v, want %q", err, "no actions to perform")
	}
}

func TestCollisionSameSizeAndMtimeDifferentContent(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	setupRes := setup(t)

	srcPath := filepath.Join(setupRes.workDir, "single-move.txt")
	srcInfo, err := os.Stat(srcPath)
	if err != nil {
		t.Fatalf("stat src: %v", err)
	}

	// Same byte length (11 bytes) and identical mtime, different content.
	destPath := filepath.Join(setupRes.destMove, "single-move.txt")
	if err := os.WriteFile(destPath, []byte("other bytes"), 0o644); err != nil {
		t.Fatalf("write dest: %v", err)
	}
	sameTime := time.Unix(srcInfo.ModTime().Unix(), int64(srcInfo.ModTime().Nanosecond()))
	if err := os.Chtimes(destPath, sameTime, sameTime); err != nil {
		t.Fatalf("chtimes dest: %v", err)
	}

	if err := run.Run(plan(t, setupRes), context.Background(), 6); err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	assertFile(t, destPath, "other bytes")
	assertFile(t, filepath.Join(setupRes.destMove, "single-move_001.txt"), setupRes.contents["single-move.txt"])
}
