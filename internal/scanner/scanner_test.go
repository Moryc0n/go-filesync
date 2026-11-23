package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanReturnsFileMetadata(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "hello.txt")

	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	entries, err := Scan(root, ErrSkip)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}
}
