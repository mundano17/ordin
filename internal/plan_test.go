package rules

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPathInfo_matchesDataSize(t *testing.T) {
	tests := []struct {
		name     string
		size     DataSize
		fileSize int64
		want     bool
	}{
		{
			name:     "disabled datasize",
			size:     DataSize{Enable: false},
			fileSize: 1000,
			want:     true,
		},
		{
			name: "matches datasize KB",
			size: DataSize{
				Enable: true,
				Max:    20,
				Min:    5,
				Unit:   "KB",
			},
			fileSize: 10 * 1024,
			want:     true,
		},
		{
			name: "min greater than filesize GB",
			size: DataSize{
				Enable: true,
				Max:    20,
				Min:    5,
				Unit:   "GB",
			},
			fileSize: 1 * 1024,
			want:     false,
		},
		{
			name: "inf max MB",
			size: DataSize{
				Enable: true,
				Min:    15,
				Unit:   "MB",
			},
			fileSize: 17 * 1024 * 1024,
			want:     true,
		},
		{
			name: "equal match MB",
			size: DataSize{
				Enable: true,
				Equal:  12,
				Unit:   "MB",
			},
			fileSize: 12 * 1024 * 1024,
			want:     true,
		},
	}
	var p PathInfo
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := p.matchesDataSize(tt.size, tt.fileSize)
			if got != tt.want {
				t.Errorf("matchesDataSize() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_addPath(t *testing.T) {
	tests := []struct {
		name  string
		act   Action
		check func(p *PathAction) bool
	}{
		{
			name: "copy only",
			act: Action{
				Copy: "dest",
			},
			check: func(p *PathAction) bool {
				return len(p.DestPaths) == 1 && p.DestPaths[0] == "dest"
			},
		},
		{
			name: "move only",
			act: Action{
				Move: "dest",
			},
			check: func(p *PathAction) bool {
				return p.DestPaths[0] == "dest" && len(p.DestPaths) == 1 && p.ToDelete == true
			},
		},
		{
			name: "delete only",
			act: Action{
				Delete: true,
			},
			check: func(p *PathAction) bool {
				return len(p.DestPaths) == 0 && p.ToDelete
			},
		},
	}
	p := PathInfo{
		SrcPath: "src",
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := map[string]*PathAction{}
			addPath(tt.act, p, m)
			if got := tt.check(m[p.SrcPath]); !got {
				t.Errorf("addpath() = %v, want true", got)
			}
		})
	}
}

func TestPlanner(t *testing.T) {
	dir := t.TempDir()

	files := []string{
		"filenamePatterns.txt",
		"filenamePatterns.pdf",
		"anotherFile.txt",
		"nested/filenamePatterns.txt",
	}

	for _, name := range files {
		path := filepath.Join(dir, name)

		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte("hello"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	rule := Rule{
		Name: "testcase",
		Options: RuleOptions{
			Name:      "filenamePatterns",
			Extension: ".",
			DataSize: DataSize{
				Max:    10,
				Min:    0,
				Equal:  0,
				Enable: true,
				Unit:   "MB",
			},
			Action: Action{
				Move:   "dest",
				Delete: false,
			},
			Enable:   true,
			Priority: 1,
		},
	}

	got, err := Planner([]Rule{rule}, dir)
	if err != nil {
		t.Errorf("Planner() error = %v", err)
	}

	if len(got) != 3 {
		t.Errorf("Planner() returned %d actions, want 3", len(got))
	}

	for _, name := range []string{
		"filenamePatterns.txt",
		"filenamePatterns.pdf",
		"nested/filenamePatterns.txt",
	} {
		path := filepath.Join(dir, name)
		action, ok := got[path]

		if !ok {
			t.Errorf("Planner() missing action for %s", name)
			continue
		}

		if !action.ToDelete {
			t.Errorf("%s: ToDelete = false, want true", name)
		}

		if action.PathInfo.FileName != filepath.Base(name) {
			t.Errorf("FileName = %s, want %s",
				action.PathInfo.FileName, filepath.Base(name))
		}

		if action.PathInfo.SrcPath != path {
			t.Errorf("SrcPath = %s, want %s",
				action.PathInfo.SrcPath, path)
		}

		if action.PathInfo.IsSymLink {
			t.Errorf("%s: IsSymLink = true, want false", name)
		}
	}
}
