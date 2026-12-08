package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionApplyCLIAndRollback(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "hello.txt")
	if err := os.WriteFile(path, []byte("saved"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, diagnostic bytes.Buffer
	if code := run([]string{"version", "create", root}, &out, &diagnostic); code != 0 {
		t.Fatal(diagnostic.String())
	}
	hash := strings.Fields(out.String())[1]
	if err := os.WriteFile(path, []byte("current"), 0o644); err != nil {
		t.Fatal(err)
	}
	extra := filepath.Join(root, "extra.txt")
	if err := os.WriteFile(extra, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := run([]string{"version", "apply", hash, root, "--apply"}, &out, &diagnostic); code != 0 {
		t.Fatalf("apply code %d: %s", code, diagnostic.String())
	}
	if diagnostic.Len() != 0 {
		t.Fatal(diagnostic.String())
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "saved" {
		t.Fatalf("file: %q %v", b, err)
	}
	if _, err := os.Stat(extra); err != nil {
		t.Fatal("default deleted extra", err)
	}
	if !strings.Contains(out.String(), "REMOVE: 0") || !strings.Contains(out.String(), "Version applied") {
		t.Fatal(out.String())
	}
	var rollback string
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, "Rollback version: ") {
			rollback = strings.TrimPrefix(line, "Rollback version: ")
		}
	}
	if rollback == "" {
		t.Fatal("missing rollback output")
	}
	out.Reset()
	if code := run([]string{"version", "apply", hash, root, "--apply", "--delete"}, &out, &diagnostic); code != 0 {
		t.Fatal(diagnostic.String())
	}
	if _, err := os.Stat(extra); !os.IsNotExist(err) {
		t.Fatal("delete did not remove extra")
	}
	out.Reset()
	if code := run([]string{"version", "apply", rollback, root, "--apply", "--delete"}, &out, &diagnostic); code != 0 {
		t.Fatal(diagnostic.String())
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "current" {
		t.Fatalf("rollback: %q %v", b, err)
	}
	if b, err := os.ReadFile(extra); err != nil || string(b) != "keep" {
		t.Fatalf("rollback extra: %q %v", b, err)
	}
}

func TestVersionApplyCLIRejectsInvalidModes(t *testing.T) {
	for _, flags := range [][]string{{}, {"--delete"}, {"--preview", "--apply"}, {"--apply", "--apply"}, {"--apply", "--unknown"}, {"--preview", "--delete"}} {
		var out, diagnostic bytes.Buffer
		args := append([]string{"version", "apply", "hash", "folder"}, flags...)
		if code := run(args, &out, &diagnostic); code != 2 || out.Len() != 0 || diagnostic.Len() == 0 {
			t.Fatalf("flags %v: code %d, out %q, err %q", flags, code, out.String(), diagnostic.String())
		}
	}
}

func TestVersionApplyCLIPreflightFailure(t *testing.T) {
	root := t.TempDir()
	var out, diagnostic bytes.Buffer
	if code := run([]string{"version", "apply", strings.Repeat("a", 64), root, "--apply"}, &out, &diagnostic); code != 1 {
		t.Fatalf("code %d, stderr %s", code, diagnostic.String())
	}
	if out.Len() != 0 || !strings.Contains(diagnostic.String(), "version apply failed") {
		t.Fatalf("out %q, stderr %q", out.String(), diagnostic.String())
	}
}
