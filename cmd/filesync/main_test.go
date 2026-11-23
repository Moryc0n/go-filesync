package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunScanPrintsFileMetadata(t *testing.T) {
	root := t.TempDir()
	filePath := filepath.Join(root, "hello.txt")

	if err := os.WriteFile(filePath, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"scan", root}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("got exit code %d, want 0; stderr: %s", code, stderr.String())
	}

	if !strings.Contains(stdout.String(), "hello.txt") {
		t.Fatalf("output does not contain file name: %s", stdout.String())
	}

	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}
}

func TestRunScanReturnsCodeOneForMissingFolder(t *testing.T) {
	root := filepath.Join(t.TempDir(), "missing")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"scan", root}, &stdout, &stderr)

	if code != 1 {
		t.Fatalf("expected code 1, got %d", code)
	}
}
