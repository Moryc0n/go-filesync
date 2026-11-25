package diff

import "sort"

type Entry struct {
	Path   string
	Size   int64
	SHA256 string
}

type Result struct {
	Added    []string
	Modified []string
	Deleted  []string
}

func Compare(oldEntries, newEntries []Entry) Result {
	oldByPath := make(map[string]Entry, len(oldEntries))
	newByPath := make(map[string]Entry, len(newEntries))

	for _, entry := range oldEntries {
		oldByPath[entry.Path] = entry
	}
	for _, entry := range newEntries {
		newByPath[entry.Path] = entry
	}

	result := Result{}

	for _, entry := range newEntries {
		oldEntry, exists := oldByPath[entry.Path]
		if !exists {
			result.Added = append(result.Added, entry.Path)
			continue
		}

		if oldEntry.Size != entry.Size || oldEntry.SHA256 != entry.SHA256 {
			result.Modified = append(result.Modified, entry.Path)
		}
	}

	for _, entry := range oldEntries {
		if _, exists := newByPath[entry.Path]; !exists {
			result.Deleted = append(result.Deleted, entry.Path)
		}
	}

	sort.Strings(result.Added)
	sort.Strings(result.Modified)
	sort.Strings(result.Deleted)

	return result
}
