package publication

import (
	"errors"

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
	snapshot, err := s.repository.Load(versionHash)
	if err != nil {
		return nil, ErrVersionNotFound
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
