package version

import (
	"fmt"
	"sort"

	"filesync/internal/scanner"
)

type ChangePlan struct {
	Add    []File
	Update []File
	Remove []string
}

func Plan(snapshot Snapshot, current []File) ChangePlan {
	currentByPath := make(map[string]File, len(current))
	for _, file := range current {
		currentByPath[file.Path] = file
	}

	plan := ChangePlan{}
	for _, wanted := range snapshot.Files {
		currentFile, ok := currentByPath[wanted.Path]
		if !ok {
			plan.Add = append(plan.Add, wanted)
			continue
		}
		if currentFile.SHA256 != wanted.SHA256 {
			plan.Update = append(plan.Update, wanted)
		}
		delete(currentByPath, wanted.Path)
	}
	for path := range currentByPath {
		plan.Remove = append(plan.Remove, path)
	}

	sort.Slice(plan.Add, func(i, j int) bool { return plan.Add[i].Path < plan.Add[j].Path })
	sort.Slice(plan.Update, func(i, j int) bool { return plan.Update[i].Path < plan.Update[j].Path })
	sort.Strings(plan.Remove)
	return plan
}

func (r Repository) PlanApply(hash, target string) (ChangePlan, error) {
	snapshot, err := r.Load(hash)
	if err != nil {
		return ChangePlan{}, err
	}
	entries, err := scanner.Scan(target, scanner.ErrStop)
	if err != nil {
		return ChangePlan{}, err
	}
	current := make([]File, 0, len(entries))
	for _, entry := range entries {
		if entry.Error != "" {
			return ChangePlan{}, fmt.Errorf("scan %s: %s", entry.Path, entry.Error)
		}
		current = append(current, File{
			Path: entry.Path, Size: entry.Size, SHA256: entry.SHA256,
		})
	}
	return Plan(snapshot, current), nil
}
