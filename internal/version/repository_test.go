package version

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRepositorySaveLoadAndList(t *testing.T) {
	source := t.TempDir()
	repositoryRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "hello.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	snapshot, err := NewSnapshot([]File{{Path: "hello.txt", Size: 5, SHA256: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"}}, "")
	if err != nil {
		t.Fatal(err)
	}

	repository := NewRepository(repositoryRoot)
	if err := repository.Save(snapshot, source); err != nil {
		t.Fatal(err)
	}

	versionPath := filepath.Join(repositoryRoot, ".filesync", "versions", snapshot.Version+".json")
	objectPath := filepath.Join(repositoryRoot, ".filesync", "objects", snapshot.Files[0].SHA256)
	if _, err := os.Stat(versionPath); err != nil {
		t.Fatalf("version file is missing: %v", err)
	}

	if _, err := os.Stat(objectPath); err != nil {
		t.Fatalf("object file is missing: %v", err)
	}

	got, err := repository.Load(snapshot.Version)
	if err != nil {
		t.Fatal(err)
	}

	if got.Version != snapshot.Version || len(got.Files) != 1 || got.Files[0] != snapshot.Files[0] {
		t.Fatalf("loaded snapshot mismatch: got %+v, want %+v", got, snapshot)
	}

	list, err := repository.List()
	if err != nil {
		t.Fatal(err)
	}

	if len(list) != 1 || list[0].Version != snapshot.Version {
		t.Fatalf("unexpected versions: %+v", list)
	}
}
