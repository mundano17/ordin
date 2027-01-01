package manifest

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteAndReadEntries(t *testing.T) {
	now := time.Now().Truncate(time.Nanosecond)
	want := []Entry{
		{
			SrcPath:     "/work/report.pdf",
			DestPath:    "/dest/report.pdf",
			Operation:   Move,
			OperationID: 0,
			Size:        128,
			Modtime:     now,
		},
		{
			SrcPath:     "/work/notes.md",
			DestPath:    "/dest/notes.md",
			Operation:   Copy,
			OperationID: 1,
			Size:        64,
			Modtime:     now.Add(-time.Minute),
		},
		{
			SrcPath:     "/work/junk.tmp",
			DestPath:    "",
			Operation:   Delete,
			OperationID: 2,
			Size:        16,
			Modtime:     now.Add(-time.Hour),
		},
	}

	logPath := filepath.Join(t.TempDir(), "log.ndjson")
	if err := WriteEntries(want, logPath); err != nil {
		t.Fatalf("WriteEntries() failed: %v", err)
	}

	if _, err := os.Stat(logPath + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("expected temp file %s.tmp to be removed, got err=%v", logPath, err)
	}

	got, err := ReadEntries(logPath)
	if err != nil {
		t.Fatalf("ReadEntries() failed: %v", err)
	}

	if len(got) != len(want) {
		t.Fatalf("got %d entries, want %d", len(got), len(want))
	}

	for i := range want {
		if got[i].SrcPath != want[i].SrcPath ||
			got[i].DestPath != want[i].DestPath ||
			got[i].Operation != want[i].Operation ||
			got[i].OperationID != want[i].OperationID ||
			got[i].Size != want[i].Size ||
			!got[i].Modtime.Equal(want[i].Modtime) {
			t.Errorf("entry[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestWriteAndReadEntriesEmpty(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "empty.ndjson")
	if err := WriteEntries([]Entry{}, logPath); err != nil {
		t.Fatalf("WriteEntries() failed: %v", err)
	}

	got, err := ReadEntries(logPath)
	if err != nil {
		t.Fatalf("ReadEntries() failed: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("got %d entries, want 0", len(got))
	}
}

func TestReadEntriesMissingFile(t *testing.T) {
	_, err := ReadEntries(filepath.Join(t.TempDir(), "missing.ndjson"))
	if err == nil {
		t.Fatal("ReadEntries() succeeded unexpectedly on missing file")
	}
}
