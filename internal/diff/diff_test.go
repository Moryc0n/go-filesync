package diff

import (
	"slices"
	"testing"
)

func TestCompareClassifiesEntries(t *testing.T) {
	oldEntries := []Entry{
		{Path: "same.txt", Size: 5, SHA256: "same"},
		{Path: "changed.txt", Size: 5, SHA256: "old"},
		{Path: "deleted.txt", Size: 7, SHA256: "deleted"},
	}

	newEntries := []Entry{
		{Path: "same.txt", Size: 5, SHA256: "same"},
		{Path: "changed.txt", Size: 8, SHA256: "new"},
		{Path: "added.txt", Size: 6, SHA256: "added"},
	}

	result := Compare(oldEntries, newEntries)

	if len(result.Added) != 1 || result.Added[0] != "added.txt" {
		t.Fatalf("unexpected added: %#v", result.Added)
	}

	if len(result.Modified) != 1 || result.Modified[0] != "changed.txt" {
		t.Fatalf("unexpected modified: %#v", result.Modified)
	}

	if len(result.Deleted) != 1 || result.Deleted[0] != "deleted.txt" {
		t.Fatalf("unexpected deleted: %#v", result.Deleted)
	}
}

func TestCompareSortsResultsByPath(t *testing.T) {
	oldEntries := []Entry{
		{Path: "z-modified.txt", Size: 1, SHA256: "old"},
		{Path: "d-deleted.txt", Size: 1, SHA256: "deleted"},
		{Path: "b-modified.txt", Size: 1, SHA256: "old"},
		{Path: "a-deleted.txt", Size: 1, SHA256: "deleted"},
	}

	newEntries := []Entry{
		{Path: "e-added.txt", Size: 1, SHA256: "added"},
		{Path: "b-modified.txt", Size: 1, SHA256: "new"},
		{Path: "c-added.txt", Size: 1, SHA256: "added"},
		{Path: "z-modified.txt", Size: 1, SHA256: "new"},
	}

	result := Compare(oldEntries, newEntries)

	wantAdded := []string{"c-added.txt", "e-added.txt"}
	wantModified := []string{"b-modified.txt", "z-modified.txt"}
	wantDeleted := []string{"a-deleted.txt", "d-deleted.txt"}

	if !slices.Equal(result.Added, wantAdded) {
		t.Fatalf("added = %#v, want %#v", result.Added, wantAdded)
	}

	if !slices.Equal(result.Modified, wantModified) {
		t.Fatalf("modified = %#v, want %#v", result.Modified, wantModified)
	}

	if !slices.Equal(result.Deleted, wantDeleted) {
		t.Fatalf("deleted = %#v, want %#v", result.Deleted, wantDeleted)
	}
}
