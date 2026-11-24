package diff

import "testing"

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
