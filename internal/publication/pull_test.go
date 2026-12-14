package publication

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"filesync/internal/scanner"
	"filesync/internal/version"
)

func TestFetchVersionStoresSnapshotAndObjectsWithoutApplyingFiles(t *testing.T) {
	sourceRoot := t.TempDir()
	targetRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(sourceRoot, "a.txt"), []byte("from source"), 0o644); err != nil {
		t.Fatal(err)
	}
	snapshot := saveFetchedSnapshot(t, sourceRoot)
	remote := NewService(version.NewRepository(sourceRoot), Policy{Grants: []Grant{{Principal: "alice", Versions: []string{snapshot.Version}}}})
	if err := FetchVersion("alice", remote, version.NewRepository(targetRoot), snapshot.Version); err != nil {
		t.Fatal(err)
	}
	got, err := version.NewRepository(targetRoot).Load(snapshot.Version)
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != snapshot.Version || len(got.Files) != 1 {
		t.Fatalf("got snapshot %#v, want %#v", got, snapshot)
	}
	if _, err := os.Stat(filepath.Join(targetRoot, "a.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("fetch applied a file to target root: %v", err)
	}
	data, err := version.NewRepository(targetRoot).ReadObject(snapshot.Files[0].SHA256)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "from source" {
		t.Fatalf("got object %q, want %q", data, "from source")
	}
}

func TestFetchVersionRejectsUnauthorizedVersion(t *testing.T) {
	sourceRoot := t.TempDir()
	targetRoot := t.TempDir()
	snapshot := saveFetchedSnapshot(t, sourceRoot)
	remote := NewService(version.NewRepository(sourceRoot), Policy{})
	if err := FetchVersion("bob", remote, version.NewRepository(targetRoot), snapshot.Version); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("got %v, want access denied", err)
	}
	if _, err := version.NewRepository(targetRoot).Load(snapshot.Version); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("target repository changed after denied fetch: %v", err)
	}
}

func saveFetchedSnapshot(t *testing.T, root string) version.Snapshot {
	t.Helper()
	entries, err := scanner.Scan(root, scanner.ErrStop)
	if err != nil {
		t.Fatal(err)
	}
	files := make([]version.File, 0, len(entries))
	for _, entry := range entries {
		files = append(files, version.File{Path: entry.Path, Size: entry.Size, SHA256: entry.SHA256})
	}
	snapshot, err := version.NewSnapshot(files, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := version.NewRepository(root).Save(snapshot, root); err != nil {
		t.Fatal(err)
	}
	return snapshot
}
