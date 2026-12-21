package version

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const ShortHashLength = 8

var ErrAmbiguousVersionHash = errors.New("error: full sha cant be established: 2 or more matches")

func ShortHash(hash string) string {
	if len(hash) <= ShortHashLength {
		return hash
	}
	return hash[:ShortHashLength]
}

type Repository struct {
	root string
}

func NewRepository(root string) Repository {
	return Repository{root: root}
}

func (r Repository) filesyncRoot() string {
	return filepath.Join(r.root, ".filesync")
}

func (r Repository) Save(snapshot Snapshot, sourceRoot string) error {
	if snapshot.Version == "" {
		return errors.New("snapshot has no version")
	}

	objectsDir := filepath.Join(r.filesyncRoot(), "objects")
	versionsDir := filepath.Join(r.filesyncRoot(), "versions")
	if err := os.MkdirAll(objectsDir, 0o755); err != nil {
		return err
	}

	if err := os.MkdirAll(versionsDir, 0o755); err != nil {
		return err
	}

	for _, file := range snapshot.Files {
		if err := validateRelativePath(file.Path); err != nil {
			return err
		}

		sourcePath := filepath.Join(sourceRoot, filepath.FromSlash(file.Path))
		objectPath := filepath.Join(objectsDir, file.SHA256)
		if _, err := os.Stat(objectPath); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return err
		}

		input, err := os.Open(sourcePath)
		if err != nil {
			return fmt.Errorf("open %s: %w", file.Path, err)
		}

		temp, err := os.CreateTemp(objectsDir, ".object-*")
		if err != nil {
			input.Close()
			return err
		}

		_, copyErr := io.Copy(temp, input)
		closeTempErr := temp.Close()
		closeInputErr := input.Close()

		if copyErr != nil {
			os.Remove(temp.Name())
			return copyErr
		}

		if closeTempErr != nil {
			os.Remove(temp.Name())
			return closeTempErr
		}

		if closeInputErr != nil {
			os.Remove(temp.Name())
			return closeInputErr
		}

		if err := os.Rename(temp.Name(), objectPath); err != nil {
			os.Remove(temp.Name())
			if _, statErr := os.Stat(objectPath); statErr != nil {
				return err
			}
		}
	}

	versionPath := filepath.Join(versionsDir, snapshot.Version+".json")
	if _, err := os.Stat(versionPath); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}

	data, err := Marshal(snapshot)
	if err != nil {
		return err
	}

	temp, err := os.CreateTemp(versionsDir, ".version-*")
	if err != nil {
		return err
	}

	if _, err := temp.Write(data); err != nil {
		temp.Close()
		os.Remove(temp.Name())
		return err
	}

	if err := temp.Close(); err != nil {
		os.Remove(temp.Name())
		return err
	}

	if err := os.Rename(temp.Name(), versionPath); err != nil {
		os.Remove(temp.Name())
		if _, statErr := os.Stat(versionPath); statErr != nil {
			return err
		}
	}
	return nil
}

func (r Repository) ResolveVersionHash(hash string) (string, error) {
	if hash == "" || filepath.Base(hash) != hash || strings.ContainsAny(hash, "/\\") {
		return "", errors.New("invalid version hash")
	}
	if len(hash) != ShortHashLength {
		return hash, nil
	}
	if hash != strings.ToLower(hash) {
		return "", errors.New("invalid version hash")
	}
	if _, err := hex.DecodeString(hash); err != nil {
		return "", errors.New("invalid version hash")
	}

	entries, err := os.ReadDir(filepath.Join(r.filesyncRoot(), "versions"))
	if err != nil {
		return "", err
	}
	var match string
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		full := strings.TrimSuffix(entry.Name(), ".json")
		if !validObjectHash(full) || !strings.HasPrefix(full, hash) {
			continue
		}
		if match != "" {
			return "", ErrAmbiguousVersionHash
		}
		match = full
	}
	if match == "" {
		return "", fmt.Errorf("version %s: %w", hash, os.ErrNotExist)
	}
	return match, nil
}

func (r Repository) Load(hash string) (Snapshot, error) {
	full, err := r.ResolveVersionHash(hash)
	if err != nil {
		return Snapshot{}, err
	}
	data, err := os.ReadFile(filepath.Join(r.filesyncRoot(), "versions", full+".json"))
	if err != nil {
		return Snapshot{}, err
	}

	return Unmarshal(data)
}

func (r Repository) ReadObject(hash string) ([]byte, error) {
	if !validObjectHash(hash) {
		return nil, errors.New("invalid object hash")
	}
	return os.ReadFile(filepath.Join(r.filesyncRoot(), "objects", hash))
}

func (r Repository) Import(snapshot Snapshot, objects map[string][]byte) error {
	if snapshot.Version == "" {
		return errors.New("snapshot has no version")
	}
	expected, err := NewSnapshot(snapshot.Files, snapshot.Parent)
	if err != nil {
		return err
	}
	if expected.Version != snapshot.Version {
		return errors.New("snapshot version does not match contents")
	}
	objectsDir := filepath.Join(r.filesyncRoot(), "objects")
	versionsDir := filepath.Join(r.filesyncRoot(), "versions")
	if err := os.MkdirAll(objectsDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(versionsDir, 0o755); err != nil {
		return err
	}
	for _, file := range snapshot.Files {
		if err := validateRelativePath(file.Path); err != nil {
			return err
		}
		data, ok := objects[file.SHA256]
		if !ok {
			return fmt.Errorf("missing object %s", file.SHA256)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != file.SHA256 {
			return fmt.Errorf("object %s has invalid content hash", file.SHA256)
		}
		if int64(len(data)) != file.Size {
			return fmt.Errorf("object %s has invalid size", file.SHA256)
		}
		if err := os.WriteFile(filepath.Join(objectsDir, file.SHA256), data, 0o644); err != nil {
			return err
		}
	}
	data, err := Marshal(snapshot)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(versionsDir, snapshot.Version+".json"), data, 0o644)
}
func (r Repository) List() ([]Snapshot, error) {
	entries, err := os.ReadDir(filepath.Join(r.filesyncRoot(), "versions"))
	if err != nil {
		if os.IsNotExist(err) {
			return []Snapshot{}, nil
		}
		return nil, err
	}

	snapshots := make([]Snapshot, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		hash := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		snapshot, err := r.Load(hash)

		if err != nil {
			return nil, err
		}

		snapshots = append(snapshots, snapshot)
	}

	sort.Slice(snapshots, func(i, j int) bool {
		return snapshots[i].Version < snapshots[j].Version
	})
	return snapshots, nil
}

func validateRelativePath(path string) error {
	if path == "" || filepath.IsAbs(filepath.FromSlash(path)) {
		return fmt.Errorf("invalid relative path %q", path)
	}

	clean := filepath.Clean(filepath.FromSlash(path))
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Errorf("invalid relative path %q", path)
	}

	return nil
}
