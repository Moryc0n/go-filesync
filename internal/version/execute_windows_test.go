package version

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestApplyLockedFileReturnsRollback(t *testing.T) {
	root := t.TempDir()
	r := NewRepository(root)
	s := savedApplyVersion(t, r, map[string]string{"a.txt": "new", "z.txt": "saved"})
	putApplyFile(t, root, "z.txt", "current")
	path, err := syscall.UTF16PtrFromString(filepath.Join(root, "z.txt"))
	if err != nil {
		t.Fatal(err)
	}
	handle, err := syscall.CreateFile(path, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	result, applyErr := r.Apply(s.Version, root, ApplyOptions{})
	if err := syscall.CloseHandle(handle); err != nil {
		t.Fatal(err)
	}
	if applyErr == nil {
		t.Fatal("expected locked-file failure")
	}
	if result.RollbackVersion == "" {
		t.Fatal("missing rollback after partial execution")
	}
	wantApplyFile(t, root, "a.txt", "new")
	wantApplyFile(t, root, "z.txt", "current")
	if _, err := r.Apply(result.RollbackVersion, root, ApplyOptions{Delete: true}); err != nil {
		t.Fatal(err)
	}
	wantApplyFile(t, root, "z.txt", "current")
}

func TestApplyRejectsCaseAliases(t *testing.T) {
	for _, pair := range [][2]string{{"a.txt", "A.txt"}, {"dir/a.txt", "Dir/b.txt"}} {
		t.Run(pair[1], func(t *testing.T) {
			root := t.TempDir()
			r := NewRepository(root)
			s := savedApplyVersion(t, r, map[string]string{pair[0]: "wanted"})
			putApplyFile(t, root, pair[1], "current")
			if _, err := r.Apply(s.Version, root, ApplyOptions{Delete: true}); err == nil {
				t.Fatal("accepted case aliases")
			}
			wantApplyFile(t, root, pair[1], "current")
		})
	}
}

func TestApplyRejectsDuplicateCaseSnapshot(t *testing.T) {
	root := t.TempDir()
	r := NewRepository(root)
	s := savedApplyVersion(t, r, map[string]string{"a.txt": "saved", "z.txt": "later"})
	putApplyFile(t, root, "a.txt", "current")
	s.Files[1].Path = "A.txt"
	data, err := Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".filesync", "versions", s.Version+".json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Apply(s.Version, root, ApplyOptions{Delete: true}); err == nil || !strings.Contains(err.Error(), "duplicate path") {
		t.Fatalf("expected duplicate-path rejection, got %v", err)
	}
	wantApplyFile(t, root, "a.txt", "current")
}
