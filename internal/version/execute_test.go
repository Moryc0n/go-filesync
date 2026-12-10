package version

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func putApplyFile(t *testing.T, root, name, value string) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(value), 0o644); err != nil {
		t.Fatal(err)
	}
}
func savedApplyVersion(t *testing.T, r Repository, files map[string]string) Snapshot {
	t.Helper()
	source := t.TempDir()
	var entries []File
	for path, value := range files {
		putApplyFile(t, source, path, value)
		entries = append(entries, File{Path: path, Size: int64(len(value)), SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(value)))})
	}
	s, err := NewSnapshot(entries, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Save(s, source); err != nil {
		t.Fatal(err)
	}
	return s
}
func wantApplyFile(t *testing.T, root, path, value string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, path))
	if err != nil || string(b) != value {
		t.Fatalf("%s: %q, %v; want %q", path, b, err, value)
	}
}
func TestApplyRestoreAndManualRollback(t *testing.T) {
	for _, del := range []bool{false, true} {
		t.Run(fmt.Sprint(del), func(t *testing.T) {
			root := t.TempDir()
			r := NewRepository(root)
			s := savedApplyVersion(t, r, map[string]string{"change.txt": "saved", "nested/new.txt": "new"})
			putApplyFile(t, root, "change.txt", "current")
			putApplyFile(t, root, "extra.txt", "keep")
			result, err := r.Apply(s.Version, root, ApplyOptions{Delete: del})
			if err != nil {
				t.Fatal(err)
			}
			if result.RollbackVersion == "" {
				t.Fatal("missing rollback hash")
			}
			wantApplyFile(t, root, "change.txt", "saved")
			wantApplyFile(t, root, "nested/new.txt", "new")
			if del {
				if _, err := os.Stat(filepath.Join(root, "extra.txt")); !os.IsNotExist(err) {
					t.Fatal("extra not removed")
				}
			} else {
				wantApplyFile(t, root, "extra.txt", "keep")
			}
			if _, err := r.Apply(result.RollbackVersion, root, ApplyOptions{Delete: true}); err != nil {
				t.Fatal(err)
			}
			wantApplyFile(t, root, "change.txt", "current")
			wantApplyFile(t, root, "extra.txt", "keep")
			if _, err := os.Stat(filepath.Join(root, "nested/new.txt")); !os.IsNotExist(err) {
				t.Fatal("rollback left added file")
			}
		})
	}
}
func TestApplyPreflightDoesNotModifyTarget(t *testing.T) {
	for _, kind := range []string{"missing", "corrupt", "directory-conflict", "unsafe-path", "unsafe-hash", "reserved"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			r := NewRepository(root)
			s := savedApplyVersion(t, r, map[string]string{"a.txt": "saved", "z.txt": "later"})
			putApplyFile(t, root, "a.txt", "current")
			switch kind {
			case "missing":
				if err := os.Remove(filepath.Join(root, ".filesync", "objects", s.Files[1].SHA256)); err != nil {
					t.Fatal(err)
				}
			case "corrupt":
				putApplyFile(t, root, filepath.Join(".filesync", "objects", s.Files[1].SHA256), "bad")
			case "directory-conflict":
				if err := os.Mkdir(filepath.Join(root, "z.txt"), 0o755); err != nil {
					t.Fatal(err)
				}
			case "unsafe-path":
				s.Files[1].Path = "../escape.txt"
			case "unsafe-hash":
				s.Files[1].SHA256 = "../../escape"
			case "reserved":
				s.Files[1].Path = ".filesync/overwrite"
			}
			data, err := Marshal(s)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, ".filesync", "versions", s.Version+".json"), data, 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := r.Apply(s.Version, root, ApplyOptions{Delete: true}); err == nil {
				t.Fatal("expected rejection")
			}
			wantApplyFile(t, root, "a.txt", "current")
			if _, err := os.Stat(filepath.Join(root, "z.txt")); kind != "directory-conflict" && !os.IsNotExist(err) {
				t.Fatal("preflight wrote z.txt")
			}
		})
	}
}
func TestApplyEmptyTargetRollback(t *testing.T) {
	root := t.TempDir()
	r := NewRepository(root)
	s := savedApplyVersion(t, r, map[string]string{"new.txt": "new"})
	result, err := r.Apply(s.Version, root, ApplyOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Apply(result.RollbackVersion, root, ApplyOptions{Delete: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "new.txt")); !os.IsNotExist(err) {
		t.Fatal("empty rollback failed")
	}
}

func TestApplyCorruptRollbackObjectStopsBeforeChanges(t *testing.T) {
	root := t.TempDir()
	r := NewRepository(root)
	s := savedApplyVersion(t, r, map[string]string{"a.txt": "saved"})
	old := savedApplyVersion(t, r, map[string]string{"a.txt": "current"})
	putApplyFile(t, root, "a.txt", "current")
	putApplyFile(t, root, filepath.Join(".filesync", "objects", old.Files[0].SHA256), "broken")
	result, err := r.Apply(s.Version, root, ApplyOptions{})
	if err == nil || result.RollbackVersion != "" {
		t.Fatal("corrupt backup accepted")
	}
	wantApplyFile(t, root, "a.txt", "current")
}

func TestApplyRejectsSymlinkedVersionsDirectory(t *testing.T) {
	root := t.TempDir()
	r := NewRepository(root)
	s := savedApplyVersion(t, r, map[string]string{"a.txt": "saved"})
	putApplyFile(t, root, "a.txt", "current")
	versions := filepath.Join(root, ".filesync", "versions")
	external := filepath.Join(t.TempDir(), "versions")
	if err := os.Rename(versions, external); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, versions); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if _, err := r.Apply(s.Version, root, ApplyOptions{}); err == nil {
		t.Fatal("accepted symlinked version store")
	}
	wantApplyFile(t, root, "a.txt", "current")
}
