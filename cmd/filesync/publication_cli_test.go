package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"filesync/internal/scanner"
	"filesync/internal/version"
)

func TestPublicationCommandsServeOnlyAuthorizedManifestAndObject(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("source"), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, err := scanner.Scan(root, scanner.ErrStop)
	if err != nil {
		t.Fatal(err)
	}
	files := []version.File{{Path: entries[0].Path, Size: entries[0].Size, SHA256: entries[0].SHA256}}
	snapshot, err := version.NewSnapshot(files, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := version.NewRepository(root).Save(snapshot, root); err != nil {
		t.Fatal(err)
	}
	policy := []byte(`{"grants":[{"principal":"alice","versions":["` + snapshot.Version + `"]}]}`)
	if err := os.WriteFile(filepath.Join(root, ".filesync", "policy.json"), policy, 0o644); err != nil {
		t.Fatal(err)
	}

	var manifest bytes.Buffer
	var stderr bytes.Buffer
	if code := runWithAllDependenciesAndFetch([]string{"version", "publication-load", root, "alice", snapshot.Version[:8]}, &manifest, &stderr, nil, nil, nil, nil); code != 0 {
		t.Fatalf("manifest code=%d stderr=%q", code, stderr.String())
	}
	var got version.Snapshot
	if err := json.Unmarshal(manifest.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Version != snapshot.Version {
		t.Fatalf("manifest version=%q, want %q", got.Version, snapshot.Version)
	}

	var object bytes.Buffer
	stderr.Reset()
	request := snapshot.Version[:8] + ":" + snapshot.Files[0].SHA256
	if code := runWithAllDependenciesAndFetch([]string{"version", "publication-read", root, "alice", request}, &object, &stderr, nil, nil, nil, nil); code != 0 {
		t.Fatalf("object code=%d stderr=%q", code, stderr.String())
	}
	if object.String() != "source" {
		t.Fatalf("object=%q, want source", object.String())
	}
}

func TestPublicationCommandsRejectUnauthorizedManifest(t *testing.T) {
	root := t.TempDir()
	snapshot, err := version.NewSnapshot(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := version.NewRepository(root).Save(snapshot, root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".filesync", "policy.json"), []byte(`{"grants":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := runWithAllDependenciesAndFetch([]string{"version", "publication-load", root, "bob", snapshot.Version}, &stdout, &stderr, nil, nil, nil, nil)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}
