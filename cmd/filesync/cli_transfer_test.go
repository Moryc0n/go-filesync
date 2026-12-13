package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRunTransferLoadsVersionAndDelegatesObjects(t *testing.T) {
	root := t.TempDir()
	versionsDir := filepath.Join(root, ".filesync", "versions")
	if err := os.MkdirAll(versionsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	versionData := []byte(`{"version":"abc123","files":[{"path":"one.txt","size":1,"sha256":"hash-a"},{"path":"copy.txt","size":1,"sha256":"hash-a"},{"path":"two.txt","size":2,"sha256":"hash-b"}]}`)
	if err := os.WriteFile(filepath.Join(versionsDir, "abc123.json"), versionData, 0o644); err != nil {
		t.Fatal(err)
	}

	var gotHost, gotRoot, gotVersion string
	var gotObjects []string
	var stdout, stderr bytes.Buffer
	code := runWithDependencies(
		[]string{"transfer", "laptop-b", root, "abc123"},
		&stdout,
		&stderr,
		func(string) error { return nil },
		func(host, root, version string, objects []string) error {
			gotHost, gotRoot, gotVersion = host, root, version
			gotObjects = append([]string(nil), objects...)
			return nil
		},
	)

	if code != 0 {
		t.Fatalf("got exit code %d, stderr: %q", code, stderr.String())
	}
	if gotHost != "laptop-b" || gotRoot != root || gotVersion != "abc123" {
		t.Fatalf("sender arguments = %q, %q, %q", gotHost, gotRoot, gotVersion)
	}
	if !reflect.DeepEqual(gotObjects, []string{"hash-a", "hash-b"}) {
		t.Fatalf("objects = %#v, want [hash-a hash-b]", gotObjects)
	}
	if stdout.String() != "Version transferred: abc123\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunTransferRejectsInvalidArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runWithDependencies(
		[]string{"transfer", "laptop-b", "root"},
		&stdout,
		&stderr,
		func(string) error { return nil },
		func(string, string, string, []string) error { return nil },
	)

	if code != 2 {
		t.Fatalf("got exit code %d, want 2", code)
	}
	if stderr.String() != "usage: filesync transfer <host> <folder> <version>\n" {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
