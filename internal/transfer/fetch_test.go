package transfer

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"filesync/internal/scanner"
	"filesync/internal/version"
)

type fetchRemote struct {
	snapshot version.Snapshot
	objects  map[string][]byte
	calls    []string
	err      error
}

func (r *fetchRemote) Load(principal, hash string) (version.Snapshot, error) {
	r.calls = append(r.calls, "manifest:"+principal+":"+hash)
	if r.err != nil {
		return version.Snapshot{}, r.err
	}
	return r.snapshot, nil
}

func (r *fetchRemote) ReadObject(principal, versionHash, objectHash string) ([]byte, error) {
	r.calls = append(r.calls, "object:"+versionHash+":"+objectHash)
	if r.err != nil {
		return nil, r.err
	}
	return r.objects[objectHash], nil
}

func TestFetchDownloadsManifestThenOnlyMissingObjects(t *testing.T) {
	sourceRoot := t.TempDir()
	localRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(sourceRoot, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sourceRoot, "b.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	snapshot := saveFetchSnapshot(t, sourceRoot)
	remote := &fetchRemote{snapshot: snapshot, objects: map[string][]byte{}}
	for _, file := range snapshot.Files {
		data, err := version.NewRepository(sourceRoot).ReadObject(file.SHA256)
		if err != nil {
			t.Fatal(err)
		}
		remote.objects[file.SHA256] = data
	}
	first := snapshot.Files[0].SHA256
	if err := os.MkdirAll(filepath.Join(localRoot, ".filesync", "objects"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(localRoot, ".filesync", "objects", first), remote.objects[first], 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Fetch("alice", remote, version.NewRepository(localRoot), snapshot.Version[:8]); err != nil {
		t.Fatal(err)
	}
	if len(remote.calls) != 2 || remote.calls[0] != "manifest:alice:"+snapshot.Version[:8] || remote.calls[1] != "object:"+snapshot.Version+":"+snapshot.Files[1].SHA256 {
		t.Fatalf("remote calls = %#v", remote.calls)
	}
}

func TestFetchDoesNotModifyLocalRepositoryWhenObjectDownloadFails(t *testing.T) {
	sourceRoot := t.TempDir()
	localRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(sourceRoot, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	snapshot := saveFetchSnapshot(t, sourceRoot)
	remote := &fetchRemote{snapshot: snapshot, err: errors.New("denied")}
	if err := Fetch("alice", remote, version.NewRepository(localRoot), snapshot.Version); err == nil {
		t.Fatal("Fetch returned nil error")
	}
	if _, err := version.NewRepository(localRoot).Load(snapshot.Version); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("local repository changed after failed fetch: %v", err)
	}
}

func saveFetchSnapshot(t *testing.T, root string) version.Snapshot {
	t.Helper()
	entries, err := scanner.Scan(root, scanner.ErrStop)
	if err != nil {
		t.Fatal(err)
	}
	files := make([]version.File, 0, len(entries))
	for _, entry := range entries {
		files = append(files, version.File{Path: entry.Path, Size: entry.Size, SHA256: entry.SHA256})
	}
	snapshot, err := version.NewSnapshot(files, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := version.NewRepository(root).Save(snapshot, root); err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestSSHPublicationDoesNotSendClientSelectedPrincipal(t *testing.T) {
	snapshot, err := version.NewSnapshot(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var command Command
	remote := sshPublicationRemote{host: "alice@example", repository: "repo", run: func(got Command) ([]byte, error) {
		command = got
		return manifest, nil
	}}
	if _, err := remote.Load("forged-principal", snapshot.Version); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(command.Args, " "), "forged-principal") {
		t.Fatalf("remote command contains client principal: %#v", command.Args)
	}
	if _, err := remote.ReadObject("forged-principal", snapshot.Version, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(command.Args, " "), "forged-principal") {
		t.Fatalf("object command contains client principal: %#v", command.Args)
	}
}
