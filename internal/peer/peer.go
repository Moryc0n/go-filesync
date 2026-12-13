package peer

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type Command struct {
	Name string
	Args []string
}

type Runner func(Command) error

func Commands(host string) ([]Command, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return nil, errors.New("peer host is required")
	}

	return []Command{
		{Name: "tailscale", Args: []string{"ping", "--timeout=5s", host}},
		{Name: "ssh", Args: []string{"-o", "BatchMode=yes", "-o", "ConnectTimeout=5", host, "echo", "filesync-peer-ok"}},
	}, nil
}

func Check(host string, runner Runner) error {
	commands, err := Commands(host)
	if err != nil {
		return err
	}
	for _, command := range commands {
		if err := runner(command); err != nil {
			return fmt.Errorf("%s: %w", command.Name, err)
		}
	}
	return nil
}

func CheckHost(host string) error {
	return Check(host, func(command Command) error {
		return exec.Command(command.Name, command.Args...).Run()
	})
}
