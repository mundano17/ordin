package benchmarks_test

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"ordin/internal/parser"
	"ordin/internal/planner"
	"ordin/internal/run"
)

type testSetup struct {
	root     string
	workDir  string
	destMove string
	destCopy string
}

func makePayload(b *testing.B, sizeInBytes int64) []byte {
	b.Helper()
	data := make([]byte, sizeInBytes)
	if _, err := rand.Read(data); err != nil {
		b.Fatalf("generate random payload: %v", err)
	}
	return data
}

func makeTestSetup(b *testing.B, payload []byte, fileCount int) testSetup {
	b.Helper()
	root, err := os.MkdirTemp("", "ordin-bench-*")
	if err != nil {
		b.Fatalf("create bench temp root: %v", err)
	}
	res := testSetup{
		root:     root,
		workDir:  filepath.Join(root, "work"),
		destMove: filepath.Join(root, "dest_move"),
		destCopy: filepath.Join(root, "dest_copy"),
	}
	for _, dir := range []string{res.workDir, res.destMove, res.destCopy} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			_ = os.RemoveAll(root)
			b.Fatalf("create bench dir %s: %v", dir, err)
		}
	}

	for i := range fileCount {
		path := filepath.Join(res.workDir, fmt.Sprintf("file-%d.txt", i))
		if err := os.WriteFile(path, payload, 0o644); err != nil {
			_ = os.RemoveAll(root)
			b.Fatalf("write source file %s: %v", path, err)
		}
	}

	return res
}

func benchAction(b *testing.B, fileSize int64, fileCount int, workers int, setBytes bool, makeAction func(testSetup) parser.Action) {
	b.Setenv("XDG_CONFIG_HOME", b.TempDir())
	payload := makePayload(b, fileSize)
	if setBytes {
		b.SetBytes(fileSize * int64(fileCount))
	}

	for range b.N {
		b.StopTimer()
		res := makeTestSetup(b, payload, fileCount)
		rules := []parser.Rule{
			{
				Name: "bench txt files",
				Options: parser.RuleOptions{
					Name:      ".",
					Extension: `\.txt`,
					Action:    makeAction(res),
					DataSize:  parser.DataSize{Unit: "KB", Enable: false},
					Enable:    true,
				},
			},
		}
		actions, err := planner.Planner(rules, planner.GetCompiledRules(rules), res.workDir)
		if err != nil {
			_ = os.RemoveAll(res.root)
			b.Fatalf("plan actions: %v", err)
		}
		b.StartTimer()

		err = run.Run(actions, context.Background(), workers)
		b.StopTimer()
		_ = os.RemoveAll(res.root)
		if err != nil {
			b.Fatalf("Run() failed: %v", err)
		}
	}

	b.ReportMetric(float64(fileCount*b.N)/b.Elapsed().Seconds(), "files/s")
}

func BenchmarkRun(b *testing.B) {
	const (
		fileSize  = 1024 * 1024 // 1 MiB
		fileCount = 1000
	)

	b.Run("Move-1000x1MB", func(b *testing.B) {
		benchAction(b, fileSize, fileCount, 6, false, func(s testSetup) parser.Action {
			return parser.Action{Move: s.destMove}
		})
	})

	for _, w := range []int{1, 2, 4, 6, 8, 16} {
		b.Run(fmt.Sprintf("Copy-1000x1MB-w%d", w), func(b *testing.B) {
			benchAction(b, fileSize, fileCount, w, true, func(s testSetup) parser.Action {
				return parser.Action{Copy: s.destCopy}
			})
		})
	}

	b.Run("Delete-1000x1MB", func(b *testing.B) {
		benchAction(b, fileSize, fileCount, 6, false, func(s testSetup) parser.Action {
			return parser.Action{Delete: true}
		})
	})
}
