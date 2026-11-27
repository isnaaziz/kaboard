package audit

import (
	"os"
	"path/filepath"
	"testing"

	"kaboard/internal/model"
)

func TestRotation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.log")
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	l.limit = 200
	for range 40 {
		if err := l.Record(model.AuditEntry{User: "admin", Action: "Create topic", Target: "orders"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}

	for i := 1; i <= keepFiles; i++ {
		if _, err := os.Stat(rotated(path, i)); err != nil {
			t.Fatalf("generation %d missing: %v", i, err)
		}
	}
	if _, err := os.Stat(rotated(path, keepFiles+1)); !os.IsNotExist(err) {
		t.Fatalf("generation %d should have been dropped", keepFiles+1)
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() > 200 {
		t.Fatalf("current file not bounded: %v %v", info, err)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if got := len(reopened.List(memory, "")); got < 2 {
		t.Fatalf("entries after reopen = %d, want recent history from current and previous file", got)
	}
}
