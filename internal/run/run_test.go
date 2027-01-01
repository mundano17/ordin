package run_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"ordin/internal/parser"
	"ordin/internal/planner"
	"ordin/internal/run"
)

type setupResult struct {
	workDir           string
	destMove          string
	destMoveSecond    string
	destCopy          string
	destCopySecond    string
	destCopyAndDelete string
	rules             []parser.Rule
	contents          map[string]string
}

func setup(t *testing.T) setupResult {
	t.Helper()
	result := setupResult{
		workDir:           t.TempDir(),
		destMove:          t.TempDir(),
		destMoveSecond:    t.TempDir(),
		destCopy:          t.TempDir(),
		destCopySecond:    t.TempDir(),
		destCopyAndDelete: t.TempDir(),
		contents: map[string]string{
			"only-copy.txt":             "copy only",
			"single-move.txt":           "single move",
			"multidest-move.txt":        "move to multiple destinations",
			"multidest-copy-delete.txt": "copy to multiple destinations and delete",
			"copy-delete.txt":           "copy and delete",
			"only-delete.txt":           "delete only",
			"self-move.txt":             "move to the same directory",
			"self-copy.txt":             "copy to the same directory",
		},
	}

	for name, content := range result.contents {
		path := filepath.Join(result.workDir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write source %s: %v", path, err)
		}
	}

	existingPath := filepath.Join(result.destMove, "single-move.txt")
	if err := os.WriteFile(existingPath, []byte("different content"), 0o644); err != nil {
		t.Fatalf("write preexisting destination file: %v", err)
	}
	untouchedPath := filepath.Join(result.destMove, "preexisting.txt")
	if err := os.WriteFile(untouchedPath, []byte("keep this file"), 0o644); err != nil {
		t.Fatalf("write untouched destination file: %v", err)
	}

	addRule := func(name string, action parser.Action) {
		result.rules = append(result.rules, parser.Rule{
			Name: name,
			Options: parser.RuleOptions{
				Name:      name,
				Extension: `\.txt`,
				Action:    action,
				DataSize:  parser.DataSize{Unit: "KB", Enable: false},
				Enable:    true,
			},
		})
	}
	addRule("only-copy", parser.Action{Copy: result.destCopy})
	addRule("single-move", parser.Action{Move: result.destMove})
	addRule("multidest-move", parser.Action{Move: result.destMove})
	addRule("multidest-move", parser.Action{Move: result.destMoveSecond})
	addRule("multidest-copy-delete", parser.Action{Copy: result.destCopy})
	addRule("multidest-copy-delete", parser.Action{Copy: result.destCopySecond})
	addRule("multidest-copy-delete", parser.Action{Delete: true})
	addRule("copy-delete", parser.Action{Copy: result.destCopyAndDelete})
	addRule("copy-delete", parser.Action{Delete: true})
	addRule("only-delete", parser.Action{Delete: true})
	addRule("self-move", parser.Action{Move: result.workDir})
	addRule("self-copy", parser.Action{Copy: result.workDir})
	return result
}

func plan(t *testing.T, setupRes setupResult) map[string]*planner.Action {
	t.Helper()
	if parserErr := parser.Validate(setupRes.rules); parserErr != nil {
		t.Fatalf("validate rules: %v", parserErr)
	}
	compiled := planner.GetCompiledRules(setupRes.rules)
	actions, err := planner.Planner(setupRes.rules, compiled, setupRes.workDir)
	if err != nil {
		t.Fatalf("plan actions: %v", err)
	}
	return actions
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("read %s: %v", path, err)
		return
	}
	if string(got) != want {
		t.Errorf("%s contents = %q, want %q", path, got, want)
	}
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%s should not exist, stat error = %v", path, err)
	}
}

func assertSource(t *testing.T, name string, exists bool, setupRes setupResult) {
	t.Helper()
	path := filepath.Join(setupRes.workDir, name)
	if exists {
		assertFile(t, path, setupRes.contents[name])
	} else {
		assertMissing(t, path)
	}
}

func TestRun(t *testing.T) {
	cfgDir := t.TempDir()
	// if not on linux pls change the below ENV_VAR to something better suited for your OS
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	setupRes := setup(t)

	if err := run.Run(plan(t, setupRes), context.Background()); err != nil {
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

	if err := run.Run(plan(t, setupRes), context.Background()); err == nil || err.Error() != "no actions to perform" {
		t.Errorf("second Run() error = %v, want %q", err, "no actions to perform")
	}
}
