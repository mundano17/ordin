package planner

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"ordin/internal/parser"
)

func Test_matchesDataSize(t *testing.T) {
	tests := []struct {
		name     string
		size     parser.DataSize
		fileSize int64
		want     bool
	}{
		{
			name: "size not enabled",
			size: parser.DataSize{
				Enable: false,
			},
			fileSize: 115000,
			want:     true,
		},
		{
			name: "min check",
			size: parser.DataSize{
				Enable: true,
				Min:    20488,
				Max:    0,
				Unit:   "KB",
			},
			fileSize: 2048,
			want:     false,
		},
		{
			name: "max check",
			size: parser.DataSize{
				Enable: true,
				Min:    0,
				Max:    2048,
				Unit:   "MB",
			},
			fileSize: 2049 * 1024 * 1024,
			want:     false,
		},
		{
			name: "between check",
			size: parser.DataSize{
				Enable: true,
				Min:    20488,
				Max:    30054,
				Unit:   "GB",
			},
			fileSize: 20499 * 1024 * 1024 * 1024,
			want:     true,
		},
		{
			name: "equal check",
			size: parser.DataSize{
				Enable: true,
				Min:    12345,
				Max:    67890,
				Equal:  200,
				Unit:   "GB",
			},
			fileSize: 200 * 1024 * 1024 * 1024,
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := matchesDataSize(tt.size, tt.fileSize)
			if got != tt.want {
				t.Errorf("matchesDataSize() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_addPath(t *testing.T) {
	tests := []struct {
		name          string
		act           parser.Action
		srcPath       string
		fileName      string
		wantDelete    bool
		wantDestPaths []string
	}{
		{
			name: "with delete",
			act: parser.Action{
				Move:   "dest1",
				Copy:   "dest2",
				Delete: true,
			},
			srcPath:       "srcPath",
			fileName:      "fileName",
			wantDestPaths: []string{"dest2", "dest1"},
			wantDelete:    true,
		},
		{
			name: "without delete , with move",
			act: parser.Action{
				Move:   "dest1",
				Copy:   "dest2",
				Delete: false,
			},
			srcPath:       "srcPath",
			fileName:      "fileName",
			wantDestPaths: []string{"dest2", "dest1"},
			wantDelete:    true,
		},
		{
			name: "without delete and move",
			act: parser.Action{
				Move:   "",
				Copy:   "dest2",
				Delete: false,
			},
			srcPath:       "srcPath",
			fileName:      "fileName",
			wantDestPaths: []string{"dest2"},
			wantDelete:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(*testing.T) {
			m := map[string]*Action{}
			addPath(tt.act, tt.srcPath, tt.fileName, m)

			keyFound := false

			for key, value := range m {
				if key != tt.srcPath {
					t.Errorf("additional key added")
				} else {
					keyFound = true

					got := slices.Sorted(maps.Keys(value.DestPaths))
					want := slices.Clone(tt.wantDestPaths)
					slices.Sort(want)
					if !slices.Equal(got, want) {
						t.Errorf("destPaths are invalid %v", value.DestPaths)
					}

					if value.ToDelete != tt.wantDelete {
						t.Errorf("wantDelete = %v, got %v", tt.wantDelete, value.ToDelete)
					}
				}
			}

			if !keyFound {
				t.Error("required source path not found")
			}
		})
	}
}

func TestPlanner(t *testing.T) {
	workDir := t.TempDir()
	destMove := t.TempDir()
	destCopy := t.TempDir()

	writeFile := func(rel string, size int) string {
		t.Helper()
		full := filepath.Join(workDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, make([]byte, size), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
		return full
	}

	reportPDF := writeFile("report.pdf", 1024)
	subPDF := writeFile(filepath.Join("sub", "nested.pdf"), 1024)
	notesMD := writeFile("notes.md", 128)
	writeFile("disabled.off", 64)
	writeFile("report.notpdf", 1024)
	writeFile("reportpdf", 1024)
	writeFile(filepath.Join(".ordin-temp-123", "staged.pdf"), 1024)
	writeFile(filepath.Join(".ordin-trash-123", "trashed.pdf"), 1024)
	writeFile("big.pdf", 3*1024*1024)

	if err := os.MkdirAll(filepath.Join(workDir, "folder.pdf"), 0o755); err != nil {
		t.Fatalf("mkdir folder.pdf: %v", err)
	}

	rules := []parser.Rule{
		{
			Name: "move small pdf",
			Options: parser.RuleOptions{
				Name:      ".",
				Extension: "pdf",
				DataSize:  parser.DataSize{Enable: true, Max: 1, Unit: "MB"},
				Action:    parser.Action{Move: destMove},
				Enable:    true,
			},
		},
		{
			Name: "copy md",
			Options: parser.RuleOptions{
				Name:      ".",
				Extension: "md",
				Action:    parser.Action{Copy: destCopy},
				Enable:    true,
			},
		},
		{
			Name: "disabled rule",
			Options: parser.RuleOptions{
				Name:      ".",
				Extension: "off",
				Action:    parser.Action{Delete: true},
				Enable:    false,
			},
		},
	}

	compiled := GetCompiledRules(rules)
	got, err := Planner(rules, compiled, workDir)
	if err != nil {
		t.Fatalf("Planner() failed: %v", err)
	}

	want := map[string]*Action{
		reportPDF: {
			FileName:  "report.pdf",
			SrcPath:   reportPDF,
			ToDelete:  true,
			DestPaths: map[string]struct{}{destMove: {}},
		},
		subPDF: {
			FileName:  "nested.pdf",
			SrcPath:   subPDF,
			ToDelete:  true,
			DestPaths: map[string]struct{}{destMove: {}},
		},
		notesMD: {
			FileName:  "notes.md",
			SrcPath:   notesMD,
			ToDelete:  false,
			DestPaths: map[string]struct{}{destCopy: {}},
		},
	}

	if len(got) != len(want) {
		t.Fatalf("Planner() returned %d actions (%v), want %d (%v)", len(got), slices.Sorted(maps.Keys(got)), len(want), slices.Sorted(maps.Keys(want)))
	}

	for src, wantAct := range want {
		gotAct, ok := got[src]
		if !ok {
			t.Errorf("missing expected action for %s", src)
			continue
		}
		if gotAct.FileName != wantAct.FileName ||
			gotAct.SrcPath != wantAct.SrcPath ||
			gotAct.ToDelete != wantAct.ToDelete ||
			!maps.Equal(gotAct.DestPaths, wantAct.DestPaths) {
			t.Errorf("action[%s] = %+v, want %+v", src, gotAct, wantAct)
		}
	}
}
