package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"filesync/internal/scanner"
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
	if len(args) < 2 || len(args) > 3 || args[0] != "scan" || (len(args) == 3 && args[2] != "--json") {
		fmt.Fprintln(stderr, "usage: filesync scan <folder> [--json]")
		return 2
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
