package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"filesync/internal/diff"
	"filesync/internal/peer"
	"filesync/internal/publication"
	"filesync/internal/scanner"
	"filesync/internal/syncplan"
	"filesync/internal/transfer"
	"filesync/internal/version"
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
	return runWithDependencies(args, stdout, stderr, peer.CheckHost, transfer.SendHost)
}

func runWithPeerChecker(args []string, stdout io.Writer, stderr io.Writer, peerChecker func(string) error) int {
	return runWithDependencies(args, stdout, stderr, peerChecker, transfer.SendHost)
}

type transferSender func(host, root, version string, objects []string) error
type peerSyncSender func(host, source, target, version string, objects []string, mode transfer.SyncMode) ([]string, error)
type versionFetcher func(host, repository, version, localRoot string) error

func runWithDependencies(args []string, stdout io.Writer, stderr io.Writer, peerChecker func(string) error, transferSender transferSender) int {
	return runWithAllDependencies(args, stdout, stderr, peerChecker, transferSender, transfer.SyncHost)
}

func runWithAllDependencies(args []string, stdout io.Writer, stderr io.Writer, peerChecker func(string) error, transferSender transferSender, peerSyncSender peerSyncSender) int {
	return runWithAllDependenciesAndFetch(args, stdout, stderr, peerChecker, transferSender, peerSyncSender, fetchVersionHost)
}

func runWithVersionFetchDependencies(args []string, stdout io.Writer, stderr io.Writer, fetcher versionFetcher) int {
	return runWithAllDependenciesAndFetch(args, stdout, stderr, peer.CheckHost, transfer.SendHost, transfer.SyncHost, fetcher)
}

func fetchVersionHost(host, repository, version, localRoot string) error {
	return transfer.FetchHost(host, repository, version, localRoot)
}

func runWithAllDependenciesAndFetch(args []string, stdout io.Writer, stderr io.Writer, peerChecker func(string) error, transferSender transferSender, peerSyncSender peerSyncSender, fetcher versionFetcher) int {
	validArgs := false

	if len(args) == 1 && args[0] == "help" {
		validArgs = true
	}

	if len(args) >= 1 && args[0] == "scan" {
		validArgs = len(args) == 2 ||
			(len(args) == 3 && args[2] == "--json")
	}

	if len(args) >= 1 && args[0] == "diff" {
		validArgs = len(args) == 3
	}

	if len(args) >= 1 && args[0] == "sync" {
		if len(args) >= 2 && args[1] == "peer" {
			validArgs = len(args) == 7 && (args[6] == "--preview" || args[6] == "--apply") && strings.TrimSpace(args[2]) != "" && strings.TrimSpace(args[3]) != "" && strings.TrimSpace(args[4]) != "" && strings.TrimSpace(args[5]) != ""
		} else {
			validArgs = len(args) == 4 && (args[3] == "--preview" || args[3] == "--apply" || args[3] == "--delete")
		}
	}

	if len(args) >= 1 && args[0] == "peer" {
		validArgs = len(args) == 3 && args[1] == "check" && strings.TrimSpace(args[2]) != ""
	}

	if len(args) >= 1 && args[0] == "transfer" {
		validArgs = len(args) == 4 && strings.TrimSpace(args[1]) != "" && strings.TrimSpace(args[2]) != "" && strings.TrimSpace(args[3]) != ""
	}

	if len(args) >= 2 && args[0] == "version" {
		validArgs = (args[1] == "create" && len(args) == 3) ||
			(args[1] == "list" && len(args) == 3) ||
			(args[1] == "show" && len(args) == 4) ||
			(args[1] == "fetch" && len(args) == 5 && strings.TrimSpace(args[2]) != "" && strings.TrimSpace(args[3]) != "" && strings.TrimSpace(args[4]) != "") ||
			((args[1] == "publication-load" || args[1] == "publication-read") && len(args) == 4 && strings.TrimSpace(args[2]) != "" && strings.TrimSpace(args[3]) != "") ||
			(args[1] == "apply" && ((len(args) == 5 && (args[4] == "--preview" || args[4] == "--apply")) ||
				(len(args) == 6 && args[4] == "--apply" && args[5] == "--delete")))
	}

	if !validArgs {
		usage := "usage: filesync scan <folder> [--json]"

		if len(args) >= 1 && args[0] == "diff" {
			usage = "usage: filesync diff <old.json> <new.json>"
		}

		if len(args) >= 1 && args[0] == "sync" {
			usage = "usage: filesync sync <target> <source> (--preview|--apply|--delete)"
			if len(args) >= 2 && args[1] == "peer" {
				usage = "usage: filesync sync peer <host> <source> <target> <version> (--preview|--apply)"
			}
		}

		if len(args) >= 1 && args[0] == "peer" {
			usage = "usage: filesync peer check <host>"
		}

		if len(args) >= 1 && args[0] == "transfer" {
			usage = "usage: filesync transfer <host> <folder> <version>"
		}

		if len(args) >= 1 && args[0] == "version" {
			usage = "usage: filesync version (create <folder>|list <folder>|show <folder> <hash>|fetch <host> <repository> <version>|apply <hash> <folder> --preview|apply <hash> <folder> --apply [--delete])"
			if len(args) >= 2 && args[1] == "fetch" {
				usage = "usage: filesync version fetch <host> <repository> <version>"
			}
		}

		fmt.Fprintln(stderr, usage)
		return 2
	}

	if args[0] == "help" {
		printHelp(stdout)
		return 0
	}

	if args[0] == "version" {
		if args[1] == "publication-load" || args[1] == "publication-read" {
			return runPublication(args[1:], stdout, stderr)
		}
		if args[1] == "fetch" {
			if err := fetcher(args[2], args[3], args[4], "."); err != nil {
				fmt.Fprintf(stderr, "version fetch failed: %v\n", err)
				return 1
			}
			fmt.Fprintf(stdout, "Version fetched: %s\n", version.ShortHash(args[4]))
			return 0
		}
		return runVersion(args[1:], stdout, stderr)
	}

	if args[0] == "peer" {
		if err := peerChecker(args[2]); err != nil {
			fmt.Fprintf(stderr, "peer check failed: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "Peer reachable: %s\n", strings.TrimSpace(args[2]))
		return 0
	}

	if args[0] == "transfer" {
		host, root, versionHash := args[1], args[2], args[3]
		snapshot, err := version.NewRepository(root).Load(versionHash)
		if err != nil {
			fmt.Fprintf(stderr, "load version failed: %v\n", err)
			return 1
		}

		objects := make([]string, 0, len(snapshot.Files))
		seen := make(map[string]struct{})
		for _, file := range snapshot.Files {
			if _, ok := seen[file.SHA256]; ok {
				continue
			}
			seen[file.SHA256] = struct{}{}
			objects = append(objects, file.SHA256)
		}

		versionHash = snapshot.Version
		if err := transferSender(host, root, versionHash, objects); err != nil {
			fmt.Fprintf(stderr, "transfer failed: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "Version transferred: %s\n", version.ShortHash(versionHash))
		return 0
	}

	if args[0] == "sync" && args[1] == "peer" {
		host, source, target, versionHash := args[2], args[3], args[4], args[5]
		snapshot, err := version.NewRepository(source).Load(versionHash)
		if err != nil {
			fmt.Fprintf(stderr, "load version failed: %v\n", err)
			return 1
		}
		versionHash = snapshot.Version
		objects := snapshotObjects(snapshot)
		missing, err := peerSyncSender(host, source, target, versionHash, objects, transfer.SyncMode(args[6]))
		if err != nil {
			fmt.Fprintf(stderr, "peer sync failed: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "Peer sync %s: %s\n", args[6], version.ShortHash(versionHash))
		fmt.Fprintf(stdout, "Missing objects: %d\n", len(missing))
		return 0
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

func runPublication(args []string, stdout io.Writer, stderr io.Writer) int {
	root, value := args[1], args[2]
	account, err := user.Current()
	if err != nil || account.Username == "" {
		fmt.Fprintf(stderr, "identify publication account failed: %v\n", err)
		return 1
	}
	principal := account.Username
	policyData, err := os.ReadFile(filepath.Join(root, ".filesync", "policy.json"))
	if err != nil {
		fmt.Fprintf(stderr, "read publication policy failed: %v\n", err)
		return 1
	}
	var policy publication.Policy
	if err := json.Unmarshal(policyData, &policy); err != nil {
		fmt.Fprintf(stderr, "parse publication policy failed: %v\n", err)
		return 1
	}
	service := publication.NewService(version.NewRepository(root), policy)
	if args[0] == "publication-load" {
		snapshot, err := service.Load(principal, value)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := json.NewEncoder(stdout).Encode(snapshot); err != nil {
			fmt.Fprintf(stderr, "write publication manifest failed: %v\n", err)
			return 1
		}
		return 0
	}
	versionHash, objectHash, ok := strings.Cut(value, ":")
	if !ok || versionHash == "" || objectHash == "" {
		fmt.Fprintln(stderr, "invalid publication object request")
		return 1
	}
	data, err := service.ReadObject(principal, versionHash, objectHash)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if _, err := stdout.Write(data); err != nil {
		fmt.Fprintf(stderr, "write publication object failed: %v\n", err)
		return 1
	}
	return 0
}

func printHelp(stdout io.Writer) {
	fmt.Fprintln(stdout, "filesync commands:")
	fmt.Fprintln(stdout, "  filesync scan <folder> [--json]")
	fmt.Fprintln(stdout, "  filesync diff <old.json> <new.json>")
	fmt.Fprintln(stdout, "  filesync sync <target> <source> (--preview|--apply|--delete)")
	fmt.Fprintln(stdout, "  filesync sync peer <host> <source> <target> <version> (--preview|--apply)")
	fmt.Fprintln(stdout, "  filesync peer check <host>")
	fmt.Fprintln(stdout, "  filesync version create <folder>")
	fmt.Fprintln(stdout, "  filesync version list <folder>")
	fmt.Fprintln(stdout, "  filesync version show <folder> <hash>")
	fmt.Fprintln(stdout, "  filesync version fetch <host> <repository> <version>")
	fmt.Fprintln(stdout, "  filesync version apply <hash> <folder> --preview")
	fmt.Fprintln(stdout, "  filesync version apply <hash> <folder> --apply [--delete]")
}

func snapshotObjects(snapshot version.Snapshot) []string {
	objects := make([]string, 0, len(snapshot.Files))
	seen := make(map[string]struct{})
	for _, file := range snapshot.Files {
		if _, ok := seen[file.SHA256]; ok {
			continue
		}
		seen[file.SHA256] = struct{}{}
		objects = append(objects, file.SHA256)
	}
	return objects
}

func runVersion(args []string, stdout io.Writer, stderr io.Writer) int {
	root := args[1]
	if args[0] == "apply" {
		root = args[2]
	}
	repository := version.NewRepository(root)

	switch args[0] {
	case "create":
		entries, err := scanner.Scan(root, scanner.ErrStop)
		if err != nil {
			fmt.Fprintf(stderr, "scan failed: %v\n", err)
			return 1
		}
		files := make([]version.File, 0, len(entries))
		for _, entry := range entries {
			if entry.Error != "" {
				fmt.Fprintf(stderr, "scan failed for %s: %s\n", entry.Path, entry.Error)
				return 1
			}
			files = append(files, version.File{
				Path: entry.Path, Size: entry.Size, SHA256: entry.SHA256,
			})
		}
		snapshot, err := version.NewSnapshot(files, "")
		if err != nil {
			fmt.Fprintf(stderr, "create snapshot failed: %v\n", err)
			return 1
		}
		if err := repository.Save(snapshot, root); err != nil {
			fmt.Fprintf(stderr, "save version failed: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "Version: %s\n", version.ShortHash(snapshot.Version))
		return 0
	case "list":
		snapshots, err := repository.List()
		if err != nil {
			fmt.Fprintf(stderr, "list versions failed: %v\n", err)
			return 1
		}
		shortCounts := make(map[string]int, len(snapshots))
		for _, snapshot := range snapshots {
			shortCounts[version.ShortHash(snapshot.Version)]++
		}
		for _, snapshot := range snapshots {
			short := version.ShortHash(snapshot.Version)
			if shortCounts[short] > 1 {
				fmt.Fprintf(stdout, "%s (%s)\t%d files\n", short, snapshot.Version, len(snapshot.Files))
				continue
			}
			fmt.Fprintf(stdout, "%s\t%d files\n", short, len(snapshot.Files))
		}
		return 0
	case "show":
		snapshot, err := repository.Load(args[2])
		if err != nil {
			fmt.Fprintf(stderr, "load version failed: %v\n", err)
			return 1
		}
		shown := struct {
			version.Snapshot
			ShortVersion string `json:"shortVersion"`
		}{Snapshot: snapshot, ShortVersion: version.ShortHash(snapshot.Version)}
		if err := json.NewEncoder(stdout).Encode(shown); err != nil {
			fmt.Fprintf(stderr, "write version failed: %v\n", err)
			return 1
		}
		return 0
	case "apply":
		if args[3] == "--apply" {
			deleteExtra := len(args) == 5 && args[4] == "--delete"
			result, err := repository.Apply(args[1], root, version.ApplyOptions{Delete: deleteExtra})
			if err != nil {
				fmt.Fprintf(stderr, "version apply failed: %v\n", err)
				if result.RollbackVersion != "" {
					fmt.Fprintln(stderr, "Target may be partially modified; automatic rollback was not performed.")
					fmt.Fprintf(stderr, "Rollback version: %s\n", version.ShortHash(result.RollbackVersion))
					fmt.Fprintf(stderr, "Restore manually: filesync version apply %s '%s' --apply --delete\n", result.RollbackVersion, strings.ReplaceAll(root, "'", "''"))
				}
				return 1
			}
			fmt.Fprintln(stdout, "Version applied")
			fmt.Fprintf(stdout, "Rollback version: %s\n", version.ShortHash(result.RollbackVersion))
			removed := 0
			if deleteExtra {
				removed = len(result.Plan.Remove)
			}
			fmt.Fprintf(stdout, "ADD: %d\nUPDATE: %d\nREMOVE: %d\n", len(result.Plan.Add), len(result.Plan.Update), removed)
			fmt.Fprintf(stdout, "Total changes: %d\n", len(result.Plan.Add)+len(result.Plan.Update)+removed)
			return 0
		}
		plan, err := repository.PlanApply(args[1], root)
		if err != nil {
			fmt.Fprintf(stderr, "plan version apply failed: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, "Version apply preview")
		fmt.Fprintf(stdout, "ADD: %d\n", len(plan.Add))
		fmt.Fprintf(stdout, "UPDATE: %d\n", len(plan.Update))
		fmt.Fprintf(stdout, "REMOVE: %d\n", len(plan.Remove))
		fmt.Fprintf(stdout, "Total changes: %d\n", len(plan.Add)+len(plan.Update)+len(plan.Remove))
		return 0
	default:
		fmt.Fprintln(stderr, "unknown version command")
		return 2
	}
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
