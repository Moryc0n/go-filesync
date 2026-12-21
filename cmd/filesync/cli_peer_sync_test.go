package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"filesync/internal/transfer"
)

func TestRunPeerSyncLoadsVersionAndDelegatesPreview(t *testing.T) {
	const fullHash = "abcdef12aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	root := t.TempDir()
	versionsDir := filepath.Join(root, ".filesync", "versions")
	if err := os.MkdirAll(versionsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	versionData := []byte(`{"version":"` + fullHash + `","files":[{"path":"one.txt","size":1,"sha256":"hash-a"},{"path":"copy.txt","size":1,"sha256":"hash-a"},{"path":"two.txt","size":2,"sha256":"hash-b"}]}`)
	if err := os.WriteFile(filepath.Join(versionsDir, fullHash+".json"), versionData, 0o644); err != nil {
		t.Fatal(err)
	}

	var gotHost, gotSource, gotTarget, gotVersion string
	var gotMode transfer.SyncMode
	var gotObjects []string
	var stdout, stderr bytes.Buffer
	code := runWithAllDependencies(
		[]string{"sync", "peer", "laptop-b", root, `C:\target`, "abcdef12", "--preview"},
		&stdout,
		&stderr,
		func(string) error { return nil },
		func(string, string, string, []string) error { return nil },
		func(host, source, target, version string, objects []string, mode transfer.SyncMode) ([]string, error) {
			gotHost, gotSource, gotTarget, gotVersion, gotMode = host, source, target, version, mode
			gotObjects = append([]string(nil), objects...)
			return []string{"hash-a", "hash-b"}, nil
		},
	)

	if code != 0 {
		t.Fatalf("got exit code %d, stderr: %q", code, stderr.String())
	}
	if gotHost != "laptop-b" || gotSource != root || gotTarget != `C:\target` || gotVersion != fullHash || gotMode != transfer.SyncPreview {
		t.Fatalf("sync arguments = %q, %q, %q, %q, %q", gotHost, gotSource, gotTarget, gotVersion, gotMode)
	}
	if !reflect.DeepEqual(gotObjects, []string{"hash-a", "hash-b"}) {
		t.Fatalf("objects = %#v, want [hash-a hash-b]", gotObjects)
	}
	if stdout.String() != "Peer sync --preview: abcdef12\nMissing objects: 2\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunPeerSyncRejectsMissingMode(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runWithAllDependencies(
		[]string{"sync", "peer", "laptop-b", "source", `C:\target`, "abc123"},
		&stdout,
		&stderr,
		func(string) error { return nil },
		func(string, string, string, []string) error { return nil },
		func(string, string, string, string, []string, transfer.SyncMode) ([]string, error) { return nil, nil },
	)
	if code != 2 {
		t.Fatalf("got exit code %d, want 2", code)
	}
	if stderr.String() != "usage: filesync sync peer <host> <source> <target> <version> (--preview|--apply)\n" {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
