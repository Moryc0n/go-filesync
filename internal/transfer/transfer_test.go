package transfer

import (
	"errors"
	"reflect"
	"testing"
)

var errPrepare = errors.New("prepare failed")

func TestCommandsBuildRemoteDirectoryManifestAndObjectTransfers(t *testing.T) {
	commands, err := Commands("laptop-b", `C:\work\go-filesync`, "abc123", []string{"hash-a", "hash-b"})
	if err != nil {
		t.Fatalf("Commands returned error: %v", err)
	}

	want := []Command{
		{Name: "ssh", Args: []string{"-o", "BatchMode=yes", "-o", "ConnectTimeout=5", "laptop-b", "powershell", "-NoProfile", "-Command", "New-Item -ItemType Directory -Force -Path .filesync\\objects,.filesync\\versions | Out-Null"}},
		{Name: "scp", Args: []string{`C:\work\go-filesync\.filesync\versions\abc123.json`, "laptop-b:.filesync/versions/abc123.json"}},
		{Name: "scp", Args: []string{`C:\work\go-filesync\.filesync\objects\hash-a`, "laptop-b:.filesync/objects/hash-a"}},
		{Name: "scp", Args: []string{`C:\work\go-filesync\.filesync\objects\hash-b`, "laptop-b:.filesync/objects/hash-b"}},
	}

	if !reflect.DeepEqual(commands, want) {
		t.Fatalf("commands = %#v, want %#v", commands, want)
	}
}

func TestCommandsRejectInvalidTransferInputs(t *testing.T) {
	tests := []struct {
		name    string
		host    string
		root    string
		version string
		objects []string
	}{
		{name: "empty host", host: " ", root: `C:\work`, version: "abc123"},
		{name: "empty root", host: "laptop-b", root: " ", version: "abc123"},
		{name: "empty version", host: "laptop-b", root: `C:\work`},
		{name: "path traversal object", host: "laptop-b", root: `C:\work`, version: "abc123", objects: []string{"..\\object"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Commands(test.host, test.root, test.version, test.objects); err == nil {
				t.Fatal("Commands returned nil error")
			}
		})
	}
}

func TestTransferStopsAfterFirstFailedCommand(t *testing.T) {
	var got []Command
	commands := []Command{
		{Name: "ssh", Args: []string{"prepare"}},
		{Name: "scp", Args: []string{"manifest"}},
	}

	err := Run(commands, func(command Command) error {
		got = append(got, command)
		if command.Name == "ssh" {
			return errPrepare
		}
		return nil
	})

	if err == nil || !reflect.DeepEqual(got, commands[:1]) {
		t.Fatalf("error=%v commands=%#v", err, got)
	}
}

func TestRunHostReturnsExternalCommandError(t *testing.T) {
	err := RunHost([]Command{{Name: "filesync-command-that-does-not-exist", Args: nil}})
	if err == nil {
		t.Fatal("RunHost returned nil error")
	}
}
