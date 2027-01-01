package run_test

import (
	"context"
	"path/filepath"
	"testing"

	"ordin/internal/run"
)

func TestUndo(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	setupRes := setup(t)

	if err := run.Run(plan(t, setupRes), context.Background()); err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	if err := run.Undo(); err != nil {
		t.Fatalf("Undo() failed: %v", err)
	}

	// check if all of the files in src file are back in there
	for name := range setupRes.contents {
		assertSource(t, name, true, setupRes)
	}

	// check if all of the files in dest are gone
	assertMissing(t, filepath.Join(setupRes.destCopy, "only-copy.txt"))
	assertFile(t, filepath.Join(setupRes.destMove, "single-move.txt"), "different content")
	assertMissing(t, filepath.Join(setupRes.destMove, "single-move_001.txt"))
	assertMissing(t, filepath.Join(setupRes.destMove, "multidest-move.txt"))
	assertMissing(t, filepath.Join(setupRes.destMoveSecond, "multidest-move.txt"))
	assertMissing(t, filepath.Join(setupRes.destCopy, "multidest-copy-delete.txt"))
	assertMissing(t, filepath.Join(setupRes.destCopySecond, "multidest-copy-delete.txt"))
	assertMissing(t, filepath.Join(setupRes.destCopyAndDelete, "copy-delete.txt"))
	assertFile(t, filepath.Join(setupRes.destMove, "preexisting.txt"), "keep this file")

	// running undo again should return an error
	if err := run.Undo(); err == nil || err.Error() != "no valid log file found" {
		t.Fatalf("re-Undo() failed: %v, expected : \"no valid log file found\"", err)
	}
}
