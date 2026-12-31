package planner

import (
	"ordin/internal/domain"
	"ordin/internal/parser"
	"slices"
	"testing"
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

			m := map[string]*domain.Action{}
			addPath(tt.act, tt.srcPath, tt.fileName, m)

			keyFound := false

			for key, value := range m {
				if key != tt.srcPath {
					t.Errorf("additional key added")
				} else {
					keyFound = true

					if !slices.Equal(value.DestPaths, tt.wantDestPaths) {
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
	tests := []struct {
		name       string
		rules      []parser.Rule
		workingDir string
		want       map[string]*domain.Action
		wantErr    bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compiled = GetCompiledRules(tt.rules)
			got, gotErr := Planner(tt.rules, compiled, tt.workingDir)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Planner() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Planner() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("Planner() = %v, want %v", got, tt.want)
			}
		})
	}
}
