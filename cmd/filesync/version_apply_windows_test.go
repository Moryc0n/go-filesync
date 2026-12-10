package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestVersionApplyCLILockedFileReportsRollback(t *testing.T) {
	root := filepath.Join(t.TempDir(), "user's folder")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "file.txt")
	if err := os.WriteFile(path, []byte("saved"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, diagnostic bytes.Buffer
	if code := run([]string{"version", "create", root}, &out, &diagnostic); code != 0 {
		t.Fatal(diagnostic.String())
	}
	hash := strings.Fields(out.String())[1]
	out.Reset()
	if err := os.WriteFile(path, []byte("current"), 0o644); err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	code := run([]string{"version", "apply", hash, root, "--apply"}, &out, &diagnostic)
	if err := syscall.CloseHandle(handle); err != nil {
		t.Fatal(err)
	}
	if code != 1 || out.Len() != 0 || !strings.Contains(diagnostic.String(), "Rollback version:") || !strings.Contains(diagnostic.String(), "partially modified") {
		t.Fatalf("code %d out %q err %q", code, out.String(), diagnostic.String())
	}
	quoted := "'" + strings.ReplaceAll(root, "'", "''") + "' --apply --delete"
	if !strings.Contains(diagnostic.String(), quoted) {
		t.Fatalf("incorrect PowerShell command: %s", diagnostic.String())
	}
}
