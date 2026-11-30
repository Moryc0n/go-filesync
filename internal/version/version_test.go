package version

import "testing"

func TestNewSnapshotHashAnyOrder(t *testing.T) {
	first := []File{
		{Path: "b.txt", Size: 2, SHA256: "bbb"},
		{Path: "a.txt", Size: 1, SHA256: "aaa"},
	}

	second := []File{
		{Path: "a.txt", Size: 1, SHA256: "aaa"},
		{Path: "b.txt", Size: 2, SHA256: "bbb"},
	}

	left, err := NewSnapshot(first, "")
	if err != nil {
		t.Fatal(err)
	}

	right, err := NewSnapshot(second, "")
	if err != nil {
		t.Fatal(err)
	}

	if left.Version == "" {
		t.Fatal("expected version hash")
	}

	if left.Version != right.Version {
		t.Fatalf("hashes differ: %q != %q", left.Version, right.Version)
	}

	if left.Files[0].Path != "a.txt" {
		t.Fatalf("files are not sorted: %+v", left.Files)
	}
}

func TestSnapshotJSONRoundTrip(t *testing.T) {
	want, err := NewSnapshot([]File{{Path: "hello.txt", Size: 5, SHA256: "abc"}}, "parent")
	if err != nil {
		t.Fatal(err)
	}

	data, err := Marshal(want)
	if err != nil {
		t.Fatal(err)
	}

	got, err := Unmarshal(data)
	if err != nil {
		t.Fatal(err)
	}

	if got.Version != want.Version || got.Parent != want.Parent || len(got.Files) != 1 || got.Files[0] != want.Files[0] {
		t.Fatalf("round-trip mismatch: got %+v, want %+v", got, want)
	}
}

func TestEmptySnapshotIsValid(t *testing.T) {
	snapshot, err := NewSnapshot(nil, "")
	if err != nil {
		t.Fatal(err)
	}

	if snapshot.Version == "" {
		t.Fatal("expected hash for empty snapshot")
	}

	if len(snapshot.Files) != 0 {
		t.Fatalf("expected no files, got %+v", snapshot.Files)
	}
}
