package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunSyncDeleteRemovesFilesOnlyInTarget(t *testing.T) {
	target := t.TempDir()
	source := t.TempDir()
	removePath := filepath.Join(target, "remove.txt")

	if err := os.WriteFile(removePath, []byte("remove"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"sync", target, source, "--delete"}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("run returned code %d, stderr %q", code, stderr.String())
	}
	if _, err := os.Stat(removePath); !os.IsNotExist(err) {
		t.Fatalf("remove.txt still exists or stat failed: %v", err)
	}
	if want := "Sync applied\nADD: 0\nUPDATE: 0\nREMOVE: 1\nTotal changes: 1\n"; stdout.String() != want {
		t.Fatalf("got stdout %q, want %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}
