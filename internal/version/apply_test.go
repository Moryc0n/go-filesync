package version

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestPlanClassifiesAddUpdateAndRemove(t *testing.T) {
	snapshot := Snapshot{
		Version: "version",
		Files: []File{
			{Path: "same.txt", Size: 4, SHA256: "same"},
			{Path: "new.txt", Size: 3, SHA256: "new"},
			{Path: "changed.txt", Size: 3, SHA256: "new-hash"},
		},
	}
	current := []File{
		{Path: "same.txt", Size: 4, SHA256: "same"},
		{Path: "changed.txt", Size: 3, SHA256: "old-hash"},
		{Path: "deleted.txt", Size: 7, SHA256: "deleted"},
	}

	plan := Plan(snapshot, current)
	if len(plan.Add) != 1 || plan.Add[0].Path != "new.txt" {
		t.Fatalf("unexpected add plan: %+v", plan.Add)
	}
	if len(plan.Update) != 1 || plan.Update[0].Path != "changed.txt" {
		t.Fatalf("unexpected update plan: %+v", plan.Update)
	}
	if len(plan.Remove) != 1 || plan.Remove[0] != "deleted.txt" {
		t.Fatalf("unexpected remove plan: %+v", plan.Remove)
	}
}

func TestRepositoryPlanApplyDoesNotModifyTarget(t *testing.T) {
	root := t.TempDir()
	source := t.TempDir()
	target := t.TempDir()

	writeFile := func(dir, name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	hash := func(content string) string {
		sum := sha256.Sum256([]byte(content))
		return hex.EncodeToString(sum[:])
	}

	writeFile(source, "same.txt", "same")
	writeFile(source, "new.txt", "new")
	writeFile(source, "changed.txt", "new")
	writeFile(target, "same.txt", "same")
	writeFile(target, "changed.txt", "old")
	writeFile(target, "deleted.txt", "delete")

	snapshot, err := NewSnapshot([]File{
		{Path: "same.txt", Size: 4, SHA256: hash("same")},
		{Path: "new.txt", Size: 3, SHA256: hash("new")},
		{Path: "changed.txt", Size: 3, SHA256: hash("new")},
	}, "")
	if err != nil {
		t.Fatal(err)
	}

	repository := NewRepository(root)
	if err := repository.Save(snapshot, source); err != nil {
		t.Fatal(err)
	}

	plan, err := repository.PlanApply(snapshot.Version, target)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Add) != 1 || plan.Add[0].Path != "new.txt" {
		t.Fatalf("unexpected add plan: %+v", plan.Add)
	}
	if len(plan.Update) != 1 || plan.Update[0].Path != "changed.txt" {
		t.Fatalf("unexpected update plan: %+v", plan.Update)
	}
	if len(plan.Remove) != 1 || plan.Remove[0] != "deleted.txt" {
		t.Fatalf("unexpected remove plan: %+v", plan.Remove)
	}

	if _, err := os.Stat(filepath.Join(target, "new.txt")); !os.IsNotExist(err) {
		t.Fatalf("preview created new.txt: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(target, "changed.txt")); err != nil {
		t.Fatal(err)
	} else if string(got) != "old" {
		t.Fatalf("preview modified changed.txt: %q", got)
	}
	if got, err := os.ReadFile(filepath.Join(target, "deleted.txt")); err != nil {
		t.Fatal(err)
	} else if string(got) != "delete" {
		t.Fatalf("preview modified deleted.txt: %q", got)
	}
}
