package syncplan

import "filesync/internal/diff"

type Plan struct {
	Add    []string
	Update []string
	Remove []string
}

func Build(targetEntries, sourceEntries []diff.Entry) Plan {
	result := diff.Compare(targetEntries, sourceEntries)

	return Plan{
		Add:    result.Added,
		Update: result.Modified,
		Remove: result.Deleted,
	}
}
