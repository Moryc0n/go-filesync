package version

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"filesync/internal/scanner"
)

const sha256HexLength = 64

type ApplyOptions struct{ Delete bool }

type ApplyResult struct {
	Plan            ChangePlan
	RollbackVersion string
}

func (r Repository) Apply(hash, target string, options ApplyOptions) (ApplyResult, error) {
	result := ApplyResult{}
	if err := checkPathChain(target); err != nil {
		return result, err
	}
	if err := checkPathChain(r.filesyncRoot()); err != nil {
		return result, err
	}
	for _, directory := range []string{"versions", "objects"} {
		if err := checkPathChain(filepath.Join(r.filesyncRoot(), directory)); err != nil {
			return result, err
		}
	}
	resolved, err := r.ResolveVersionHash(hash)
	if err != nil {
		return result, err
	}
	hash = resolved
	if !validObjectHash(hash) {
		return result, fmt.Errorf("invalid version hash")
	}
	if err := checkPathChain(filepath.Join(r.filesyncRoot(), "versions", hash+".json")); err != nil {
		return result, err
	}
	snapshot, err := r.Load(hash)
	if err != nil {
		return result, err
	}
	if err := validateApplySnapshot(snapshot); err != nil {
		return result, err
	}
	rebuilt, err := NewSnapshot(snapshot.Files, snapshot.Parent)
	if err != nil {
		return result, err
	}
	if snapshot.Version != hash || rebuilt.Version != hash {
		return result, fmt.Errorf("version hash mismatch")
	}

	current, err := scanApplyFiles(target)
	if err != nil {
		return result, err
	}
	if err := checkCaseAliases(snapshot.Files, current); err != nil {
		return result, err
	}
	result.Plan = Plan(snapshot, current)
	if err := r.verifyObjects(snapshot.Files); err != nil {
		return result, err
	}
	for _, file := range snapshot.Files {
		if err := checkDestination(target, file.Path); err != nil {
			return result, err
		}
	}
	for _, file := range current {
		if err := checkDestination(target, file.Path); err != nil {
			return result, err
		}
	}

	rollback, err := NewSnapshot(current, "")
	if err != nil {
		return result, err
	}
	if err := checkPathChain(filepath.Join(r.filesyncRoot(), "versions", rollback.Version+".json")); err != nil {
		return result, err
	}
	for _, file := range rollback.Files {
		if err := checkPathChain(filepath.Join(r.filesyncRoot(), "objects", file.SHA256)); err != nil {
			return result, err
		}
	}
	if err := r.Save(rollback, target); err != nil {
		return result, fmt.Errorf("save rollback: %w", err)
	}
	if err := r.verifyObjects(rollback.Files); err != nil {
		return result, fmt.Errorf("verify rollback: %w", err)
	}
	stored, err := r.Load(rollback.Version)
	if err != nil {
		return result, fmt.Errorf("load rollback: %w", err)
	}
	storedHash, err := NewSnapshot(stored.Files, stored.Parent)
	if err != nil || stored.Version != rollback.Version || storedHash.Version != rollback.Version {
		return result, fmt.Errorf("rollback snapshot mismatch")
	}
	result.RollbackVersion = rollback.Version
	for _, files := range [][]File{result.Plan.Add, result.Plan.Update} {
		for _, file := range files {
			if err := r.restoreFile(target, file); err != nil {
				return result, fmt.Errorf("restore %s: %w", file.Path, err)
			}
		}
	}
	if options.Delete {
		for _, path := range result.Plan.Remove {
			if err := checkDestination(target, path); err != nil {
				return result, err
			}
			if err := os.Remove(filepath.Join(target, filepath.FromSlash(path))); err != nil {
				return result, fmt.Errorf("remove %s: %w", path, err)
			}
		}
	}
	return result, nil
}

func scanApplyFiles(target string) ([]File, error) {
	err := filepath.WalkDir(target, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symbolic link not supported: %s", path)
		}
		if d.IsDir() && path != target && (d.Name() == ".filesync" || d.Name() == ".git") {
			return filepath.SkipDir
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			return fmt.Errorf("not a regular file: %s", path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	entries, err := scanner.Scan(target, scanner.ErrStop)
	if err != nil {
		return nil, err
	}
	files := make([]File, 0, len(entries))
	for _, entry := range entries {
		if entry.Error != "" {
			return nil, fmt.Errorf("scan %s: %s", entry.Path, entry.Error)
		}
		if err := validateApplyPath(entry.Path); err != nil {
			return nil, err
		}
		files = append(files, File{Path: entry.Path, Size: entry.Size, SHA256: entry.SHA256})
	}
	return files, nil
}

func validObjectHash(hash string) bool {
	if len(hash) != sha256HexLength {
		return false
	}
	_, err := hex.DecodeString(hash)
	return err == nil && hash == strings.ToLower(hash)
}

func validateApplyPath(path string) error {
	if err := validateRelativePath(path); err != nil {
		return err
	}
	if strings.ContainsAny(path, "\\:") {
		return fmt.Errorf("invalid portable path %q", path)
	}
	for _, part := range strings.Split(path, "/") {
		upper := strings.ToUpper(strings.SplitN(part, ".", 2)[0])
		reserved := upper == "CON" || upper == "PRN" || upper == "AUX" || upper == "NUL" || (len(upper) == 4 && (strings.HasPrefix(upper, "COM") || strings.HasPrefix(upper, "LPT")) && upper[3] >= '0' && upper[3] <= '9')
		if part == "" || part == "." || part == ".." || strings.TrimRight(part, " .") != part || strings.EqualFold(part, ".filesync") || strings.EqualFold(part, ".git") || reserved || strings.ContainsAny(part, "<>\"|?*") {
			return fmt.Errorf("unsupported path %q", path)
		}
		for _, char := range part {
			if char < 32 {
				return fmt.Errorf("invalid path %q", path)
			}
		}
	}
	return nil
}

func validateApplySnapshot(s Snapshot) error {
	seen := map[string]bool{}
	for _, f := range s.Files {
		if err := validateApplyPath(f.Path); err != nil {
			return err
		}
		if f.Size < 0 || !validObjectHash(f.SHA256) {
			return fmt.Errorf("invalid object metadata for %s", f.Path)
		}
		key := strings.ToLower(f.Path)
		if seen[key] {
			return fmt.Errorf("duplicate path %s", f.Path)
		}
		seen[key] = true
	}
	for path := range seen {
		for parent := filepath.ToSlash(filepath.Dir(path)); parent != "."; parent = filepath.ToSlash(filepath.Dir(parent)) {
			if seen[parent] {
				return fmt.Errorf("file/directory conflict: %s", path)
			}
		}
	}
	return nil
}

func checkPathChain(path string) error {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	for p := absolute; ; p = filepath.Dir(p) {
		info, err := os.Lstat(p)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symbolic link not supported: %s", p)
		}
		if parent := filepath.Dir(p); parent == p {
			break
		}
	}
	return nil
}

func checkDestination(root, path string) error {
	if err := validateApplyPath(path); err != nil {
		return err
	}
	full := filepath.Join(root, filepath.FromSlash(path))
	if err := checkPathChain(full); err != nil {
		return err
	}
	info, err := os.Lstat(full)
	if err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("destination is not a regular file: %s", path)
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for p := filepath.Dir(full); ; p = filepath.Dir(p) {
		info, err := os.Stat(p)
		if err == nil {
			if !info.IsDir() {
				return fmt.Errorf("parent is not a directory: %s", p)
			}
			break
		}
		if !os.IsNotExist(err) {
			return err
		}
		if filepath.Dir(p) == p {
			break
		}
	}
	return nil
}

func (r Repository) verifyObjects(files []File) error {
	for _, file := range files {
		if !validObjectHash(file.SHA256) {
			return fmt.Errorf("invalid object hash")
		}
		path := filepath.Join(r.filesyncRoot(), "objects", file.SHA256)
		if err := checkPathChain(path); err != nil {
			return err
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("object is not a regular file: %s", file.SHA256)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		h := sha256.New()
		n, copyErr := io.Copy(h, in)
		closeErr := in.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		if n != file.Size || hex.EncodeToString(h.Sum(nil)) != file.SHA256 {
			return fmt.Errorf("object integrity mismatch for %s", file.Path)
		}
	}
	return nil
}

func (r Repository) restoreFile(root string, file File) error {
	if err := checkDestination(root, file.Path); err != nil {
		return err
	}
	destination := filepath.Join(root, filepath.FromSlash(file.Path))
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	in, err := os.Open(filepath.Join(r.filesyncRoot(), "objects", file.SHA256))
	if err != nil {
		return err
	}
	defer in.Close()
	temp, err := os.CreateTemp(filepath.Dir(destination), ".filesync-apply-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(temp, h), in)
	closeErr := temp.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if n != file.Size || hex.EncodeToString(h.Sum(nil)) != file.SHA256 {
		return fmt.Errorf("object changed while copying")
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(destination); err == nil {
		mode = info.Mode().Perm()
	}
	if err := os.Chmod(temp.Name(), mode); err != nil {
		return err
	}
	return os.Rename(temp.Name(), destination)
}

func checkCaseAliases(groups ...[]File) error {
	seen := map[string]string{}
	for _, files := range groups {
		for _, file := range files {
			parts := strings.Split(file.Path, "/")
			for i := range parts {
				path := strings.Join(parts[:i+1], "/")
				key := strings.ToLower(path)
				if previous, ok := seen[key]; ok && previous != path {
					return fmt.Errorf("case-conflicting paths: %s and %s", previous, path)
				}
				seen[key] = path
			}
		}
	}
	return nil
}
