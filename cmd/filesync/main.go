package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"filesync/internal/diff"
	"filesync/internal/scanner"
	"filesync/internal/syncplan"
)

type ManifestEntry struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	Error  string `json:"error,omitempty"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	validArgs := false

	if len(args) >= 1 && args[0] == "scan" {
		validArgs = len(args) == 2 ||
			(len(args) == 3 && args[2] == "--json")
	}

	if len(args) >= 1 && args[0] == "diff" {
		validArgs = len(args) == 3
	}

	if len(args) >= 1 && args[0] == "sync" {
		validArgs = len(args) == 4 && (args[3] == "--preview" || args[3] == "--apply" || args[3] == "--delete")
	}

	if !validArgs {
		usage := "usage: filesync scan <folder> [--json]"

		if len(args) >= 1 && args[0] == "diff" {
			usage = "usage: filesync diff <old.json> <new.json>"
		}

		if len(args) >= 1 && args[0] == "sync" {
			usage = "usage: filesync sync <target> <source> (--preview|--apply|--delete)"
		}

		fmt.Fprintln(stderr, usage)
		return 2
	}

	if args[0] == "sync" {
		targetEntries, err := scanner.Scan(args[1], scanner.ErrStop)
		if err != nil {
			fmt.Fprintf(stderr, "scan target failed: %v\n", err)
			return 1
		}

		sourceEntries, err := scanner.Scan(args[2], scanner.ErrStop)
		if err != nil {
			fmt.Fprintf(stderr, "scan source failed: %v\n", err)
			return 1
		}

		targetDiffEntries := make([]diff.Entry, 0, len(targetEntries))
		for _, entry := range targetEntries {
			targetDiffEntries = append(targetDiffEntries, diff.Entry{
				Path:   entry.Path,
				Size:   entry.Size,
				SHA256: entry.SHA256,
			})
		}

		sourceDiffEntries := make([]diff.Entry, 0, len(sourceEntries))
		for _, entry := range sourceEntries {
			sourceDiffEntries = append(sourceDiffEntries, diff.Entry{
				Path:   entry.Path,
				Size:   entry.Size,
				SHA256: entry.SHA256,
			})
		}

		plan := syncplan.Build(targetDiffEntries, sourceDiffEntries)
		total := len(plan.Add) + len(plan.Update) + len(plan.Remove)

		if args[3] == "--apply" || args[3] == "--delete" {
			if err := applySync(args[1], args[2], plan); err != nil {
				fmt.Fprintf(stderr, "sync apply failed: %v\n", err)
				return 1
			}
			if args[3] == "--delete" {
				if err := deleteSync(args[1], plan); err != nil {
					fmt.Fprintf(stderr, "sync delete failed: %v\n", err)
					return 1
				}
			}

			fmt.Fprintln(stdout, "Sync applied")
		} else {
			fmt.Fprintln(stdout, "Sync preview")
		}

		fmt.Fprintf(stdout, "ADD: %d\n", len(plan.Add))
		fmt.Fprintf(stdout, "UPDATE: %d\n", len(plan.Update))
		fmt.Fprintf(stdout, "REMOVE: %d\n", len(plan.Remove))
		fmt.Fprintf(stdout, "Total changes: %d\n", total)
		return 0
	}

	if args[0] == "diff" {
		oldData, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintf(stderr, "read old manifest failed: %v\n", err)
			return 1
		}

		newData, err := os.ReadFile(args[2])
		if err != nil {
			fmt.Fprintf(stderr, "read new manifest failed: %v\n", err)
			return 1
		}

		var oldManifest []ManifestEntry
		if err := json.Unmarshal(oldData, &oldManifest); err != nil {
			fmt.Fprintf(stderr, "parse old manifest failed: %v\n", err)
			return 1
		}

		var newManifest []ManifestEntry
		if err := json.Unmarshal(newData, &newManifest); err != nil {
			fmt.Fprintf(stderr, "parse new manifest failed: %v\n", err)
			return 1
		}

		oldEntries := make([]diff.Entry, 0, len(oldManifest))
		for _, entry := range oldManifest {
			oldEntries = append(oldEntries, diff.Entry{
				Path:   entry.Path,
				Size:   entry.Size,
				SHA256: entry.SHA256,
			})
		}

		newEntries := make([]diff.Entry, 0, len(newManifest))
		for _, entry := range newManifest {
			newEntries = append(newEntries, diff.Entry{
				Path:   entry.Path,
				Size:   entry.Size,
				SHA256: entry.SHA256,
			})
		}

		result := diff.Compare(oldEntries, newEntries)

		for _, path := range result.Added {
			fmt.Fprintf(stdout, "ADDED\t%s\n", path)
		}
		for _, path := range result.Modified {
			fmt.Fprintf(stdout, "MODIFIED\t%s\n", path)
		}
		for _, path := range result.Deleted {
			fmt.Fprintf(stdout, "DELETED\t%s\n", path)
		}

		return 0
	}

	entries, err := scanner.Scan(args[1], scanner.ErrSkip)
	if err != nil {
		fmt.Fprintf(stderr, "scan failed: %v\n", err)
		return 1
	}

	if len(args) == 3 {
		manifest := make([]ManifestEntry, 0, len(entries))

		for _, entry := range entries {
			item := ManifestEntry{
				Path:   entry.Path,
				Size:   entry.Size,
				SHA256: entry.SHA256,
				Error:  entry.Error,
			}

			manifest = append(manifest, item)
		}

		if err := json.NewEncoder(stdout).Encode(manifest); err != nil {
			fmt.Fprintf(stderr, "write failed: %v\n", err)
			return 1
		}

		for _, entry := range entries {
			if entry.Error != "" {
				return 1
			}
		}

		return 0
	}

	hadErrors := false

	for _, entry := range entries {
		if entry.Error != "" {
			fmt.Fprintf(stdout, "ERROR %s: %s\n", entry.Path, entry.Error)
			hadErrors = true
			continue
		}

		fmt.Fprintf(stdout, "%s\t%d\t%s\n", entry.Path, entry.Size, entry.SHA256)
	}

	if hadErrors {
		return 1
	}

	return 0
}

func applySync(target, source string, plan syncplan.Plan) error {
	for _, path := range append(plan.Add, plan.Update...) {
		sourcePath := filepath.Join(source, filepath.FromSlash(path))
		targetPath := filepath.Join(target, filepath.FromSlash(path))

		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return fmt.Errorf("create directory for %s: %w", path, err)
		}

		if err := copyFile(sourcePath, targetPath); err != nil {
			return fmt.Errorf("copy %s: %w", path, err)
		}
	}

	return nil
}

func deleteSync(target string, plan syncplan.Plan) error {
	for _, path := range plan.Remove {
		targetPath := filepath.Join(target, filepath.FromSlash(path))
		if err := os.Remove(targetPath); err != nil {
			return fmt.Errorf("remove %s: %w", path, err)
		}
	}

	return nil
}

func copyFile(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(target)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}

	return out.Close()
}
