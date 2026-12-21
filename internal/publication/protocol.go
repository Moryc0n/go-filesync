package publication

import (
	"errors"
	"strings"

	"filesync/internal/version"
)

var (
	ErrAccessDenied    = errors.New("publication access denied")
	ErrVersionNotFound = errors.New("published version not found")
	ErrObjectNotFound  = errors.New("published object not found")
)

type Service struct {
	repository version.Repository
	policy     Policy
}

func NewService(repository version.Repository, policy Policy) Service {
	return Service{repository: repository, policy: policy}
}

func (s Service) List(principal string) ([]version.Snapshot, error) {
	snapshots, err := s.repository.List()
	if err != nil {
		return nil, err
	}
	allowed := make([]version.Snapshot, 0, len(snapshots))
	for _, snapshot := range snapshots {
		if s.policy.AllowsVersion(principal, snapshot.Version, true) {
			allowed = append(allowed, snapshot)
		}
	}
	return allowed, nil
}

func (s Service) Load(principal, hash string) (version.Snapshot, error) {
	if len(hash) == version.ShortHashLength {
		snapshots, err := s.List(principal)
		if err != nil {
			return version.Snapshot{}, err
		}
		var match *version.Snapshot
		for i := range snapshots {
			if strings.HasPrefix(snapshots[i].Version, hash) {
				if match != nil {
					return version.Snapshot{}, version.ErrAmbiguousVersionHash
				}
				match = &snapshots[i]
			}
		}
		if match == nil {
			return version.Snapshot{}, ErrVersionNotFound
		}
		return *match, nil
	}
	snapshot, err := s.repository.Load(hash)
	if err != nil {
		return version.Snapshot{}, ErrVersionNotFound
	}
	if !s.policy.AllowsVersion(principal, snapshot.Version, true) {
		return version.Snapshot{}, ErrAccessDenied
	}
	return snapshot, nil
}

func (s Service) ReadObject(principal, versionHash, objectHash string) ([]byte, error) {
	snapshot, err := s.Load(principal, versionHash)
	if err != nil {
		return nil, err
	}
	if !s.policy.AllowsObject(principal, snapshot, objectHash) {
		return nil, ErrAccessDenied
	}
	data, err := s.repository.ReadObject(objectHash)
	if err != nil {
		return nil, ErrObjectNotFound
	}
	return data, nil
}
