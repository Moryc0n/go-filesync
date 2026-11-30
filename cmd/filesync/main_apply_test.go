package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunSyncApplyCopiesAddsAndUpdatesWithoutRemoving(t *testing.T) {
	target := t.TempDir()
	source := t.TempDir()

	write := func(root, name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	write(target, "changed.txt", "old")
	write(target, "remove.txt", "keep")
	write(source, "changed.txt", "new")
	write(source, "add.txt", "add")

	var stdout, stderr bytes.Buffer
	code := run([]string{"sync", target, source, "--apply"}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("run returned code %d, stderr %q", code, stderr.String())
	}
	if got := string(mustReadFile(t, filepath.Join(target, "changed.txt"))); got != "new" {
		t.Fatalf("changed.txt = %q, want %q", got, "new")
	}
	if got := string(mustReadFile(t, filepath.Join(target, "add.txt"))); got != "add" {
		t.Fatalf("add.txt = %q, want %q", got, "add")
	}
	if got := string(mustReadFile(t, filepath.Join(target, "remove.txt"))); got != "keep" {
		t.Fatalf("remove.txt = %q, want %q", got, "keep")
	}
	if want := "Sync applied\nADD: 1\nUPDATE: 1\nREMOVE: 1\nTotal changes: 3\n"; stdout.String() != want {
		t.Fatalf("got stdout %q, want %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
