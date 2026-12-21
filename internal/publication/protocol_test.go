package publication

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"filesync/internal/scanner"
	"filesync/internal/version"
)

func TestServiceListsOnlyAuthorizedVersions(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	snapshot := saveSnapshot(t, root)
	service := NewService(version.NewRepository(root), Policy{Grants: []Grant{{Principal: "alice", Versions: []string{snapshot.Version}}}})

	got, err := service.List("alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Version != snapshot.Version {
		t.Fatalf("got versions %#v, want %q", got, snapshot.Version)
	}

	got, err = service.List("bob")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got unauthorized versions %#v", got)
	}
}

func TestServiceLoadsManifestOnlyForAuthorizedPrincipal(t *testing.T) {
	root := t.TempDir()
	snapshot := saveSnapshot(t, root)
	service := NewService(version.NewRepository(root), Policy{Grants: []Grant{{Principal: "alice", Versions: []string{snapshot.Version}}}})

	if _, err := service.Load("alice", snapshot.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Load("bob", snapshot.Version); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("got %v, want access denied", err)
	}
}

func TestServiceReadsOnlyReferencedObjectsFromAuthorizedVersion(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	snapshot := saveSnapshot(t, root)
	objectHash := snapshot.Files[0].SHA256
	service := NewService(version.NewRepository(root), Policy{Grants: []Grant{{Principal: "alice", Versions: []string{snapshot.Version}}}})

	data, err := service.ReadObject("alice", snapshot.Version, objectHash)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "a" {
		t.Fatalf("got object %q, want %q", data, "a")
	}

	if _, err := service.ReadObject("alice", snapshot.Version, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("got %v, want access denied for unreferenced object", err)
	}
}

func TestServiceReadsObjectByShortVersionAmongUnauthorizedCollision(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	snapshot := saveSnapshot(t, root)
	other := snapshot
	other.Version = snapshot.Version[:8] + strings.Repeat("f", 56)
	if other.Version == snapshot.Version {
		other.Version = snapshot.Version[:8] + strings.Repeat("0", 56)
	}
	data, err := version.Marshal(other)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".filesync", "versions", other.Version+".json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	service := NewService(version.NewRepository(root), Policy{Grants: []Grant{{Principal: "alice", Versions: []string{snapshot.Version}}}})
	got, err := service.ReadObject("alice", snapshot.Version[:8], snapshot.Files[0].SHA256)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "a" {
		t.Fatalf("object = %q, want a", got)
	}
}

func saveSnapshot(t *testing.T, root string) version.Snapshot {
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
