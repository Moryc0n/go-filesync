package publication

import "filesync/internal/version"

type PublicationRemote interface {
	Load(string, string) (version.Snapshot, error)
	ReadObject(string, string, string) ([]byte, error)
}

func FetchVersion(principal string, remote PublicationRemote, local version.Repository, hash string) error {
	snapshot, err := remote.Load(principal, hash)
	if err != nil {
		return err
	}
	objects := make(map[string][]byte, len(snapshot.Files))
	for _, file := range snapshot.Files {
		if _, ok := objects[file.SHA256]; ok {
			continue
		}
		data, err := remote.ReadObject(principal, snapshot.Version, file.SHA256)
		if err != nil {
			return err
		}
		objects[file.SHA256] = data
	}
	return local.Import(snapshot, objects)
}
