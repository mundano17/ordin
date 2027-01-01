package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"ordin/internal/run"
	"ordin/internal/undo"
)

func TestUndo(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	setupRes := setup(t)

	if err := run.Run(plan(t, setupRes), context.Background(), 6); err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	if err := undo.Undo(); err != nil {
		t.Fatalf("Undo() failed: %v", err)
	}

	for name := range setupRes.contents {
		assertSource(t, name, true, setupRes)
	}

	assertMissing(t, filepath.Join(setupRes.destCopy, "only-copy.txt"))
	assertFile(t, filepath.Join(setupRes.destMove, "single-move.txt"), "different content")
	assertMissing(t, filepath.Join(setupRes.destMove, "single-move_001.txt"))
	assertMissing(t, filepath.Join(setupRes.destMove, "multidest-move.txt"))
	assertMissing(t, filepath.Join(setupRes.destMoveSecond, "multidest-move.txt"))
	assertMissing(t, filepath.Join(setupRes.destCopy, "multidest-copy-delete.txt"))
	assertMissing(t, filepath.Join(setupRes.destCopySecond, "multidest-copy-delete.txt"))
	assertMissing(t, filepath.Join(setupRes.destCopyAndDelete, "copy-delete.txt"))
	assertFile(t, filepath.Join(setupRes.destMove, "preexisting.txt"), "keep this file")

	if err := undo.Undo(); err == nil || err.Error() != "no valid log file found" {
		t.Fatalf("re-Undo() failed: %v, expected : \"no valid log file found\"", err)
	}
}

func TestUndoBestEffortModifiedCopy(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	setupRes := setup(t)

	if err := run.Run(plan(t, setupRes), context.Background(), 6); err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	copiedPath := filepath.Join(setupRes.destCopy, "only-copy.txt")
	if err := os.WriteFile(copiedPath, []byte("user edited this copy"), 0o644); err != nil {
		t.Fatalf("edit copy: %v", err)
	}

	if err := undo.Undo(); err != nil {
		t.Fatalf("Undo() failed: %v", err)
	}
	assertFile(t, copiedPath, "user edited this copy")
	assertSource(t, "single-move.txt", true, setupRes)
	assertSource(t, "only-delete.txt", true, setupRes)
}

func TestUndoBestEffortConflicts(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	setupRes := setup(t)

	if err := run.Run(plan(t, setupRes), context.Background(), 6); err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	newMoveSrc := filepath.Join(setupRes.workDir, "single-move.txt")
	if err := os.WriteFile(newMoveSrc, []byte("brand new move src"), 0o644); err != nil {
		t.Fatalf("write new move src: %v", err)
	}
	newDeleteSrc := filepath.Join(setupRes.workDir, "only-delete.txt")
	if err := os.WriteFile(newDeleteSrc, []byte("replacement delete src"), 0o644); err != nil {
		t.Fatalf("write replacement delete src: %v", err)
	}

	if err := undo.Undo(); err != nil {
		t.Fatalf("Undo() failed: %v", err)
	}
	assertFile(t, newMoveSrc, "brand new move src")
	assertFile(t, filepath.Join(setupRes.workDir, "single-move_001.txt"), setupRes.contents["single-move.txt"])
	assertMissing(t, filepath.Join(setupRes.destMove, "single-move_001.txt"))

	assertFile(t, newDeleteSrc, "replacement delete src")
	assertFile(t, filepath.Join(setupRes.workDir, "only-delete_001.txt"), setupRes.contents["only-delete.txt"])
}

func TestUndoBestEffortModifiedMove(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	setupRes := setup(t)

	if err := run.Run(plan(t, setupRes), context.Background(), 6); err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	movedPath := filepath.Join(setupRes.destMove, "single-move_001.txt")
	if err := os.WriteFile(movedPath, []byte("edited after move"), 0o644); err != nil {
		t.Fatalf("edit moved file: %v", err)
	}

	if err := undo.Undo(); err != nil {
		t.Fatalf("Undo() failed: %v", err)
	}
	assertFile(t, movedPath, "edited after move")
	assertSource(t, "single-move.txt", false, setupRes)
	assertSource(t, "only-delete.txt", true, setupRes)
}
