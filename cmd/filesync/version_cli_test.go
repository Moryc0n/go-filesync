package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunHelpPrintsShortCommandList(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{"help"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0", code)
	}
	if !strings.Contains(stdout.String(), "filesync version create") ||
		!strings.Contains(stdout.String(), "filesync version apply") {
		t.Fatalf("help does not contain version commands: %q", stdout.String())
	}
	if strings.Contains(stdout.String(), "filesync transfer ") {
		t.Fatalf("help exposes obsolete transfer command: %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}

func TestRunVersionUsageIncludesApplyPreview(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{"version", "apply"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("got exit code %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "apply <hash> <folder> --preview") {
		t.Fatalf("usage does not describe apply preview: %q", stderr.String())
	}
}

func TestRunVersionCreateListAndShow(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "hello.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	var createOut bytes.Buffer
	var stderr bytes.Buffer
	if code := run([]string{"version", "create", root}, &createOut, &stderr); code != 0 {
		t.Fatalf("create failed with %d: %s", code, stderr.String())
	}
	fields := strings.Fields(createOut.String())
	if len(fields) != 2 || fields[0] != "Version:" || fields[1] == "" {
		t.Fatalf("unexpected create output: %q", createOut.String())
	}
	hash := fields[1]

	var listOut bytes.Buffer
	if code := run([]string{"version", "list", root}, &listOut, &stderr); code != 0 {
		t.Fatalf("list failed with %d: %s", code, stderr.String())
	}
	if !strings.Contains(listOut.String(), hash) {
		t.Fatalf("list does not contain %q: %q", hash, listOut.String())
	}

	var showOut bytes.Buffer
	if code := run([]string{"version", "show", root, hash}, &showOut, &stderr); code != 0 {
		t.Fatalf("show failed with %d: %s", code, stderr.String())
	}
	if !strings.Contains(showOut.String(), "hello.txt") {
		t.Fatalf("show does not contain file: %q", showOut.String())
	}
}

func TestVersionShortHashCollisionRequiresFullHash(t *testing.T) {
	root := t.TempDir()
	versionsDir := filepath.Join(root, ".filesync", "versions")
	if err := os.MkdirAll(versionsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	first := "deadbeef" + strings.Repeat("a", 56)
	second := "deadbeef" + strings.Repeat("b", 56)
	for _, full := range []string{first, second} {
		data := []byte(`{"version":"` + full + `","files":[]}`)
		if err := os.WriteFile(filepath.Join(versionsDir, full+".json"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out, diagnostic bytes.Buffer
	if code := run([]string{"version", "show", root, "deadbeef"}, &out, &diagnostic); code != 1 || !strings.Contains(diagnostic.String(), "error: full sha cant be established: 2 or more matches") {
		t.Fatalf("show short code=%d, out=%q, err=%q", code, out.String(), diagnostic.String())
	}
	out.Reset()
	diagnostic.Reset()
	if code := run([]string{"version", "list", root}, &out, &diagnostic); code != 0 {
		t.Fatalf("list code=%d, err=%q", code, diagnostic.String())
	}
	if !strings.Contains(out.String(), first) || !strings.Contains(out.String(), second) {
		t.Fatalf("list omitted full colliding hashes: %q", out.String())
	}
	out.Reset()
	if code := run([]string{"version", "show", root, first}, &out, &diagnostic); code != 0 {
		t.Fatalf("show full code=%d, err=%q", code, diagnostic.String())
	}
	if !strings.Contains(out.String(), `"version":"`+first+`"`) || !strings.Contains(out.String(), `"shortVersion":"deadbeef"`) {
		t.Fatalf("show full output=%q", out.String())
	}
}

func TestRunVersionApplyPreviewPrintsPlan(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "hello.txt"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "added.txt"), []byte("add"), 0o644); err != nil {
		t.Fatal(err)
	}

	var createOut bytes.Buffer
	var stderr bytes.Buffer
	if code := run([]string{"version", "create", root}, &createOut, &stderr); code != 0 {
		t.Fatalf("create failed with %d: %s", code, stderr.String())
	}
	fields := strings.Fields(createOut.String())
	if len(fields) != 2 || fields[0] != "Version:" || fields[1] == "" {
		t.Fatalf("unexpected create output: %q", createOut.String())
	}
	hash := fields[1]

	if err := os.Remove(filepath.Join(root, "added.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hello.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}

	var previewOut bytes.Buffer
	if code := run([]string{"version", "apply", hash, root, "--preview"}, &previewOut, &stderr); code != 0 {
		t.Fatalf("preview failed with %d: %s", code, stderr.String())
	}

	want := "Version apply preview\nADD: 1\nUPDATE: 1\nREMOVE: 0\nTotal changes: 2\n"
	if got := previewOut.String(); got != want {
		t.Fatalf("unexpected preview output: %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
	if got, err := os.ReadFile(filepath.Join(root, "hello.txt")); err != nil {
		t.Fatal(err)
	} else if string(got) != "new" {
		t.Fatalf("preview changed hello.txt: %q", got)
	}
	if _, err := os.Stat(filepath.Join(root, "added.txt")); !os.IsNotExist(err) {
		t.Fatalf("preview created added.txt: %v", err)
	}
}
