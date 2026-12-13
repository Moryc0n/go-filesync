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
type OutputRunner func(Command) (string, error)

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

func MissingObjects(host string, objects []string, runner OutputRunner) ([]string, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return nil, errors.New("peer host is required")
	}

	missing := make([]string, 0, len(objects))
	for _, object := range objects {
		if !validName(object) {
			return nil, fmt.Errorf("invalid object %q", object)
		}
		output, err := runner(objectProbeCommand(host, object))
		if err != nil {
			return nil, fmt.Errorf("probe object %s: %w", object, err)
		}
		switch strings.TrimSpace(output) {
		case "present":
		case "missing":
			missing = append(missing, object)
		default:
			return nil, fmt.Errorf("probe object %s: unexpected output %q", object, strings.TrimSpace(output))
		}
	}
	return missing, nil
}

func RunOutputHost(command Command) (string, error) {
	output, err := exec.Command(command.Name, command.Args...).CombinedOutput()
	return string(output), err
}

func Send(host, root, version string, objects []string, outputRunner OutputRunner, runner Runner) ([]string, error) {
	missing, err := MissingObjects(host, objects, outputRunner)
	if err != nil {
		return nil, err
	}
	commands, err := Commands(host, root, version, missing)
	if err != nil {
		return nil, err
	}
	if err := Run(commands, runner); err != nil {
		return missing, err
	}
	return missing, nil
}

func SendHost(host, root, version string, objects []string) error {
	_, err := Send(host, root, version, objects, RunOutputHost, func(command Command) error {
		return RunHost([]Command{command})
	})
	return err
}

func objectProbeCommand(host, object string) Command {
	return Command{
		Name: "ssh",
		Args: []string{
			"-o", "BatchMode=yes",
			"-o", "ConnectTimeout=5",
			host,
			"powershell", "-NoProfile", "-Command",
			"if (Test-Path (Join-Path '.filesync\\objects' $args[0])) { Write-Output present } else { Write-Output missing }",
			"--", object,
		},
	}
}

func validName(value string) bool {
	return value != "" && filepath.Base(value) == value && !strings.ContainsAny(value, `/\\`)
}
