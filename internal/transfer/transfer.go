package transfer

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

type Command struct {
	Name string
	Args []string
}

type Runner func(Command) error

func Commands(host, root, version string, objects []string) ([]Command, error) {
	host = strings.TrimSpace(host)
	root = strings.TrimSpace(root)
	version = strings.TrimSpace(version)
	if host == "" {
		return nil, errors.New("peer host is required")
	}
	if root == "" {
		return nil, errors.New("source root is required")
	}
	if !validName(version) {
		return nil, errors.New("invalid version")
	}

	commands := []Command{
		{
			Name: "ssh",
			Args: []string{
				"-o", "BatchMode=yes",
				"-o", "ConnectTimeout=5",
				host,
				"powershell", "-NoProfile", "-Command",
				"New-Item -ItemType Directory -Force -Path .filesync\\objects,.filesync\\versions | Out-Null",
			},
		},
		{
			Name: "scp",
			Args: []string{
				filepath.Join(root, ".filesync", "versions", version+".json"),
				host + ":.filesync/versions/" + version + ".json",
			},
		},
	}

	for _, object := range objects {
		if !validName(object) {
			return nil, fmt.Errorf("invalid object %q", object)
		}
		commands = append(commands, Command{
			Name: "scp",
			Args: []string{
				filepath.Join(root, ".filesync", "objects", object),
				host + ":.filesync/objects/" + object,
			},
		})
	}

	return commands, nil
}

func Run(commands []Command, runner Runner) error {
	for _, command := range commands {
		if err := runner(command); err != nil {
			return fmt.Errorf("%s: %w", command.Name, err)
		}
	}
	return nil
}

func RunHost(commands []Command) error {
	return Run(commands, func(command Command) error {
		return exec.Command(command.Name, command.Args...).Run()
	})
}

func validName(value string) bool {
	return value != "" && filepath.Base(value) == value && !strings.ContainsAny(value, `/\\`)
}
