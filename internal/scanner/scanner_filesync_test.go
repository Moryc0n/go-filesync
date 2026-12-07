package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanSkipsFileSyncDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".filesync"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".filesync", "version.json"), []byte("internal"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hello.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	entries, err := Scan(root, ErrSkip)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Path != "hello.txt" {
		t.Fatalf("unexpected entries: %+v", entries)
	}
}
