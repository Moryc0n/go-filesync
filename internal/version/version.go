package version

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
)

type File struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type Snapshot struct {
	Version string `json:"version"`
	Parent  string `json:"parent,omitempty"`
	Files   []File `json:"files"`
}

type snapshotContent struct {
	Parent string `json:"parent,omitempty"`
	Files  []File `json:"files"`
}

func NewSnapshot(files []File, parent string) (Snapshot, error) {
	copied := append([]File(nil), files...)
	sort.Slice(copied, func(i, j int) bool {
		return copied[i].Path < copied[j].Path
	})

	for i := 1; i < len(copied); i++ {
		if copied[i-1].Path == copied[i].Path {
			return Snapshot{}, errors.New("duplicate file path")
		}
	}

	content, err := json.Marshal(snapshotContent{Parent: parent, Files: copied})
	if err != nil {
		return Snapshot{}, err
	}
	hash := sha256.Sum256(content)

	if copied == nil {
		copied = []File{}
	}
	return Snapshot{
		Version: hex.EncodeToString(hash[:]),
		Parent:  parent,
		Files:   copied,
	}, nil
}

func Marshal(snapshot Snapshot) ([]byte, error) {
	return json.Marshal(snapshot)
}

func Unmarshal(data []byte) (Snapshot, error) {
	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return Snapshot{}, err
	}
	if snapshot.Files == nil {
		snapshot.Files = []File{}
	}
	return snapshot, nil
}
