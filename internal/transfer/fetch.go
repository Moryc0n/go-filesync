package transfer

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"filesync/internal/publication"
	"filesync/internal/version"
)

type BytesRunner func(Command) ([]byte, error)

func Fetch(principal string, remote publication.PublicationRemote, local version.Repository, hash string) error {
	snapshot, err := remote.Load(principal, hash)
	if err != nil {
		return err
	}
	objects := make(map[string][]byte, len(snapshot.Files))
	for _, file := range snapshot.Files {
		if _, ok := objects[file.SHA256]; ok {
			continue
		}
		data, localErr := local.ReadObject(file.SHA256)
		if localErr != nil || !validFetchObject(file, data) {
			data, err = remote.ReadObject(principal, snapshot.Version, file.SHA256)
			if err != nil {
				return err
			}
		}
		if !validFetchObject(file, data) {
			return fmt.Errorf("object %s has invalid content or size", file.SHA256)
		}
		objects[file.SHA256] = data
	}
	return local.Import(snapshot, objects)
}

func FetchHost(host, repository, versionHash, localRoot string) error {
	host = strings.TrimSpace(host)
	repository = strings.TrimSpace(repository)
	versionHash = strings.TrimSpace(versionHash)
	localRoot = strings.TrimSpace(localRoot)
	if host == "" {
		return errors.New("peer host is required")
	}
	if repository == "" || localRoot == "" {
		return errors.New("repository roots are required")
	}
	if !validName(versionHash) {
		return errors.New("invalid version")
	}
	remote := sshPublicationRemote{host: host, repository: repository, run: RunBytesHost}
	return Fetch(host, remote, version.NewRepository(localRoot), versionHash)
}

type sshPublicationRemote struct {
	host       string
	repository string
	run        BytesRunner
}

func (r sshPublicationRemote) Load(principal, hash string) (version.Snapshot, error) {
	data, err := r.run(publicationCommand(r.host, r.repository, principal, hash, "load"))
	if err != nil {
		return version.Snapshot{}, fmt.Errorf("load publication manifest: %w", err)
	}
	snapshot, err := version.Unmarshal(data)
	if err != nil {
		return version.Snapshot{}, fmt.Errorf("decode publication manifest: %w", err)
	}
	return snapshot, nil
}

func (r sshPublicationRemote) ReadObject(principal, versionHash, objectHash string) ([]byte, error) {
	data, err := r.run(publicationCommand(r.host, r.repository, principal, versionHash+":"+objectHash, "read"))
	if err != nil {
		return nil, fmt.Errorf("read publication object %s: %w", objectHash, err)
	}
	return data, nil
}

func publicationCommand(host, repository, principal, value, operation string) Command {
	remote := fmt.Sprintf("filesync.exe version publication-%s %s %s %s", operation, quotePowerShell(repository), quotePowerShell(principal), quotePowerShell(value))
	return Command{Name: "ssh", Args: []string{"-n", "-T", "-o", "BatchMode=yes", "-o", "ConnectTimeout=5", host, "powershell", "-NoProfile", "-Command", remote}}
}

func RunBytesHost(command Command) ([]byte, error) {
	cmd := exec.Command(command.Name, command.Args...)
	stdout, err := os.CreateTemp("", "filesync-stdout-*")
	if err != nil {
		return nil, err
	}
	stdoutPath := stdout.Name()
	defer os.Remove(stdoutPath)
	stderr, err := os.CreateTemp("", "filesync-stderr-*")
	if err != nil {
		_ = stdout.Close()
		return nil, err
	}
	stderrPath := stderr.Name()
	defer os.Remove(stderrPath)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	runErr := cmd.Run()
	stdoutCloseErr := stdout.Close()
	stderrCloseErr := stderr.Close()
	output, readErr := os.ReadFile(stdoutPath)
	if runErr != nil {
		diagnostic, readErr := os.ReadFile(stderrPath)
		if readErr == nil && len(diagnostic) > 0 {
			return nil, fmt.Errorf("%w: %s", runErr, strings.TrimSpace(string(diagnostic)))
		}
		return nil, runErr
	}
	if stdoutCloseErr != nil {
		return nil, stdoutCloseErr
	}
	if stderrCloseErr != nil {
		return nil, stderrCloseErr
	}
	if readErr != nil {
		return nil, readErr
	}
	return output, nil
}

func validFetchObject(file version.File, data []byte) bool {
	sum := sha256.Sum256(data)
	return int64(len(data)) == file.Size && hex.EncodeToString(sum[:]) == file.SHA256
}
