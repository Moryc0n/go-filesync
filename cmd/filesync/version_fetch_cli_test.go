package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpListsVersionFetch(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runWithVersionFetchDependencies(
		[]string{"help"},
		&stdout,
		&stderr,
		func(string, string, string, string) error { return nil },
	)

	if code != 0 {
		t.Fatalf("got exit code %d, stderr: %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "filesync version fetch <host> <repository> <version>") {
		t.Fatalf("help does not list version fetch: %q", stdout.String())
	}
}

func TestRunVersionFetchDelegatesToFetcherAndDoesNotApplyFiles(t *testing.T) {
	root := t.TempDir()
	sentinel := filepath.Join(root, "keep.txt")
	if err := os.WriteFile(sentinel, []byte("unchanged"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	var gotHost, gotRepository, gotVersion, gotLocalRoot string
	code := runWithVersionFetchDependencies(
		[]string{"version", "fetch", "peer-a", "D:/repo", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		&stdout,
		&stderr,
		func(host, repository, version, localRoot string) error {
			gotHost, gotRepository, gotVersion, gotLocalRoot = host, repository, version, localRoot
			return nil
		},
	)

	if code != 0 {
		t.Fatalf("got exit code %d, stderr: %q", code, stderr.String())
	}
	if gotHost != "peer-a" || gotRepository != "D:/repo" || gotVersion == "" || gotLocalRoot != "." {
		t.Fatalf("fetcher arguments = %q, %q, %q, %q", gotHost, gotRepository, gotVersion, gotLocalRoot)
	}
	if stdout.String() != "Version fetched: "+gotVersion+"\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
	data, err := os.ReadFile(sentinel)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "unchanged" {
		t.Fatalf("fetch changed working-tree file: %q", data)
	}
}

func TestRunVersionFetchRejectsInvalidArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runWithVersionFetchDependencies(
		[]string{"version", "fetch", "peer-a", "D:/repo"},
		&stdout,
		&stderr,
		func(string, string, string, string) error { return nil },
	)

	if code != 2 {
		t.Fatalf("got exit code %d, want 2", code)
	}
	if stderr.String() != "usage: filesync version fetch <host> <repository> <version>\n" {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
