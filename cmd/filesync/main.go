package main

import (
	"fmt"
	"io"
	"os"

	"filesync/internal/scanner"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) != 2 || args[0] != "scan" {
		fmt.Fprintln(stderr, "usage: filesync scan <folder>")
		return 2
	}

	entries, err := scanner.Scan(args[1], scanner.ErrSkip)
	if err != nil {
		fmt.Fprintf(stderr, "scan failed: %v\n", err)
		return 1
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
