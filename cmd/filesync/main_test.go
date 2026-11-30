package main

import (
	"bytes"
	"encoding/json"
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

func TestRunScanJSONPrintsManifest(t *testing.T) {
	root := t.TempDir()
	filePath := filepath.Join(root, "hello.txt")

	if err := os.WriteFile(filePath, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"scan", root, "--json"}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("got exit code %d, want 0; stderr: %s", code, stderr.String())
	}

	var manifest []struct {
		Path   string `json:"path"`
		Size   int64  `json:"size"`
		SHA256 string `json:"sha256"`
	}

	if err := json.Unmarshal(stdout.Bytes(), &manifest); err != nil {
		t.Fatalf("output is not valid JSON: %v; output: %s", err, stdout.String())
	}

	if len(manifest) != 1 {
		t.Fatalf("expected 1 manifest entry, got %d", len(manifest))
	}

	if !strings.HasSuffix(manifest[0].Path, "hello.txt") {
		t.Fatalf("expected path to end with hello.txt, got %q", manifest[0].Path)
	}

	if manifest[0].Size != 5 {
		t.Fatalf("expected size 5, got %d", manifest[0].Size)
	}

	if manifest[0].SHA256 == "" {
		t.Fatal("expected SHA-256 in manifest")
	}

	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}
}

func TestManifestEntryEncodesJSON(t *testing.T) {
	entry := ManifestEntry{
		Path:   "hello.txt",
		Size:   5,
		SHA256: "abc123",
	}

	data, err := json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}

	got := string(data)
	want := `{"path":"hello.txt","size":5,"sha256":"abc123"}`

	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}
func TestRunScanRejectsInvalidArguments(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"scan"}, &stdout, &stderr)

	if code != 2 {
		t.Fatalf("got exit code %d, want 2", code)
	}

	if stdout.Len() != 0 {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}

	if stderr.String() != "usage: filesync scan <folder> [--json]\n" {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}

func TestRunScanRejectsUnknownFlag(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"scan", t.TempDir(), "--wrong"}, &stdout, &stderr)

	if code != 2 {
		t.Fatalf("got exit code %d, want 2", code)
	}

	if stdout.Len() != 0 {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}

	if stderr.String() != "usage: filesync scan <folder> [--json]\n" {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}

func TestRunDiffPrintsChanges(t *testing.T) {
	root := t.TempDir()
	oldPath := filepath.Join(root, "old.json")
	newPath := filepath.Join(root, "new.json")

	oldManifest := []ManifestEntry{
		{Path: "same.txt", Size: 5, SHA256: "same"},
		{Path: "changed.txt", Size: 5, SHA256: "old"},
		{Path: "deleted.txt", Size: 7, SHA256: "deleted"},
	}

	newManifest := []ManifestEntry{
		{Path: "same.txt", Size: 5, SHA256: "same"},
		{Path: "changed.txt", Size: 8, SHA256: "new"},
		{Path: "added.txt", Size: 6, SHA256: "added"},
	}

	oldData, err := json.Marshal(oldManifest)
	if err != nil {
		t.Fatal(err)
	}

	newData, err := json.Marshal(newManifest)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(oldPath, oldData, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(newPath, newData, 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{"diff", oldPath, newPath}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("got exit code %d, want 0; stderr: %s", code, stderr.String())
	}
	want := "ADDED\tadded.txt\nMODIFIED\tchanged.txt\nDELETED\tdeleted.txt\n"
	if stdout.String() != want {
		t.Fatalf("got output %q, want %q", stdout.String(), want)
	}
}

func TestRunDiffRejectsInvalidArguments(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"diff"}, &stdout, &stderr)

	if code != 2 {
		t.Fatalf("got exit code %d, want 2", code)
	}

	if stdout.Len() != 0 {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}

	want := "usage: filesync diff <old.json> <new.json>\n"
	if stderr.String() != want {
		t.Fatalf("got stderr %q, want %q", stderr.String(), want)
	}
}

func TestRunSyncPreviewPrintsSummary(t *testing.T) {
	target := t.TempDir()
	source := t.TempDir()

	write := func(root, name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	write(target, "changed.txt", "old")
	write(target, "remove.txt", "remove")
	write(source, "changed.txt", "new")
	write(source, "add.txt", "add")

	var stdout, stderr bytes.Buffer
	code := run([]string{"sync", target, source, "--preview"}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("run returned code %d, stderr %q", code, stderr.String())
	}

	want := "Sync preview\nADD: 1\nUPDATE: 1\nREMOVE: 1\nTotal changes: 3\n"
	if stdout.String() != want {
		t.Fatalf("got stdout %q, want %q", stdout.String(), want)
	}
}

func TestRunSyncRejectsInvalidArguments(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"sync"}, &stdout, &stderr)

	if code != 2 {
		t.Fatalf("got exit code %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}

	want := "usage: filesync sync <target> <source> (--preview|--apply|--delete)\n"
	if stderr.String() != want {
		t.Fatalf("got stderr %q, want %q", stderr.String(), want)
	}
}
