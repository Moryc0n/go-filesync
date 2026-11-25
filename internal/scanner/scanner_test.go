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

func TestScanSkipsGitDirectory(t *testing.T) {
	root := t.TempDir()

	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "config"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hello.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	entries, err := Scan(root, ErrSkip)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Path != "hello.txt" {
		t.Fatalf("expected hello.txt, got %s", entries[0].Path)
	}
}

func TestScanStoresPathsRelativeToRoot(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "sub", "hello.txt")

	if err := os.MkdirAll(filepath.Dir(nested), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(nested, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	entries, err := Scan(root, ErrSkip)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}
	if entries[0].Path != "sub/hello.txt" {
		t.Fatalf("got path %q, want %q", entries[0].Path, "sub/hello.txt")
	}
}
