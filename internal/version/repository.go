package version

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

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

func (r Repository) Load(hash string) (Snapshot, error) {
	if filepath.Base(hash) != hash || strings.ContainsAny(hash, "/\\") {
		return Snapshot{}, errors.New("invalid version hash")
	}

	data, err := os.ReadFile(filepath.Join(r.filesyncRoot(), "versions", hash+".json"))
	if err != nil {
		return Snapshot{}, err
	}

	return Unmarshal(data)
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
