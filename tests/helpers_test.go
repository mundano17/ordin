package integration_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"ordin/internal/parser"
	"ordin/internal/planner"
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
	if err := parser.Validate(setupRes.rules); err != nil {
		t.Fatalf("validate rules: %v", err)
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
