package publication

import (
	"encoding/hex"
	"strings"

	"filesync/internal/version"
)

const versionHashLength = 64

type Grant struct {
	Principal   string   `json:"principal"`
	Versions    []string `json:"versions,omitempty"`
	AllExisting bool     `json:"allExisting,omitempty"`
	AllFuture   bool     `json:"allFuture,omitempty"`
}

type Policy struct {
	Grants []Grant `json:"grants"`
}

func (p Policy) AllowsVersion(principal, hash string, existing bool) bool {
	principal = strings.TrimSpace(principal)
	if principal == "" || !validHash(hash) {
		return false
	}

	for _, grant := range p.Grants {
		if strings.TrimSpace(grant.Principal) != principal {
			continue
		}
		if grant.AllFuture || (grant.AllExisting && existing) {
			return true
		}
		for _, allowed := range grant.Versions {
			if allowed == hash {
				return true
			}
		}
	}
	return false
}

func (p Policy) AllowsObject(principal string, snapshot version.Snapshot, objectHash string) bool {
	if !p.AllowsVersion(principal, snapshot.Version, true) || !validHash(objectHash) {
		return false
	}
	for _, file := range snapshot.Files {
		if file.SHA256 == objectHash {
			return true
		}
	}
	return false
}

func validHash(hash string) bool {
	if len(hash) != versionHashLength || hash != strings.ToLower(hash) {
		return false
	}
	_, err := hex.DecodeString(hash)
	return err == nil
}
