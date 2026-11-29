package syncplan

import (
	"slices"
	"testing"

	"filesync/internal/diff"
)

func TestBuildUsesSourceAsReference(t *testing.T) {
	target := []diff.Entry{
		{Path: "same.txt", Size: 4, SHA256: "same"},
		{Path: "changed.txt", Size: 3, SHA256: "old"},
		{Path: "target-only.txt", Size: 6, SHA256: "old"},
	}

	source := []diff.Entry{
		{Path: "same.txt", Size: 4, SHA256: "same"},
		{Path: "changed.txt", Size: 3, SHA256: "new"},
		{Path: "source-only.txt", Size: 7, SHA256: "new"},
	}

	plan := Build(target, source)

	if !slices.Equal(plan.Add, []string{"source-only.txt"}) {
		t.Fatalf("add = %#v, want %#v", plan.Add, []string{"source-only.txt"})
	}

	if !slices.Equal(plan.Update, []string{"changed.txt"}) {
		t.Fatalf("update = %#v, want %#v", plan.Update, []string{"changed.txt"})
	}

	if !slices.Equal(plan.Remove, []string{"target-only.txt"}) {
		t.Fatalf("remove = %#v, want %#v", plan.Remove, []string{"target-only.txt"})
	}
}
