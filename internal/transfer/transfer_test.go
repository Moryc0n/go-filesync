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

func TestMissingObjectsUsesRemoteProbeAndKeepsOnlyMissing(t *testing.T) {
	var got []Command
	runner := func(command Command) (string, error) {
		got = append(got, command)
		if command.Args[len(command.Args)-1] == "hash-a" {
			return "present\r\n", nil
		}
		return "missing\r\n", nil
	}

	missing, err := MissingObjects("laptop-b", []string{"hash-a", "hash-b"}, runner)
	if err != nil {
		t.Fatalf("MissingObjects returned error: %v", err)
	}
	if !reflect.DeepEqual(missing, []string{"hash-b"}) {
		t.Fatalf("missing = %#v, want [hash-b]", missing)
	}
	if len(got) != 2 || got[0].Name != "ssh" || got[1].Name != "ssh" {
		t.Fatalf("probe commands = %#v", got)
	}
}

func TestMissingObjectsRejectsUnexpectedProbeOutput(t *testing.T) {
	_, err := MissingObjects("laptop-b", []string{"hash-a"}, func(Command) (string, error) {
		return "unknown\n", nil
	})
	if err == nil {
		t.Fatal("MissingObjects returned nil error")
	}
}

func TestSendTransfersOnlyMissingObjects(t *testing.T) {
	var transferred []Command
	missing, err := Send(
		"laptop-b",
		`C:\work\go-filesync`,
		"abc123",
		[]string{"hash-a", "hash-b"},
		func(command Command) (string, error) {
			if command.Args[len(command.Args)-1] == "hash-a" {
				return "present", nil
			}
			return "missing", nil
		},
		func(command Command) error {
			transferred = append(transferred, command)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("Send returned error: %v", err)
	}
	if !reflect.DeepEqual(missing, []string{"hash-b"}) {
		t.Fatalf("missing = %#v, want [hash-b]", missing)
	}
	for _, command := range transferred {
		for _, arg := range command.Args {
			if arg == "hash-a" {
				t.Fatalf("present object was transferred: %#v", command)
			}
		}
	}
}

func TestSyncPreviewProbesButDoesNotTransferOrApply(t *testing.T) {
	var transferred []Command
	missing, err := Sync(
		"laptop-b",
		`C:\work\go-filesync`,
		`C:\target`,
		"abc123",
		[]string{"hash-a"},
		SyncPreview,
		func(Command) (string, error) { return "missing", nil },
		func(command Command) error {
			transferred = append(transferred, command)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("Sync returned error: %v", err)
	}
	if !reflect.DeepEqual(missing, []string{"hash-a"}) {
		t.Fatalf("missing = %#v, want [hash-a]", missing)
	}
	if len(transferred) != 0 {
		t.Fatalf("preview transferred commands = %#v", transferred)
	}
}

func TestSyncApplyTransfersObjectsThenRunsRemoteApply(t *testing.T) {
	var transferred []Command
	_, err := Sync(
		"laptop-b",
		`C:\work\go-filesync`,
		`C:\target`,
		"abc123",
		[]string{"hash-a"},
		SyncApply,
		func(Command) (string, error) { return "missing", nil },
		func(command Command) error {
			transferred = append(transferred, command)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("Sync returned error: %v", err)
	}
	if len(transferred) != 4 {
		t.Fatalf("transferred commands = %#v, want directory, manifest, object, apply", transferred)
	}
	last := transferred[len(transferred)-1]
	if last.Name != "ssh" || last.Args[len(last.Args)-1] != "filesync.exe version apply abc123 'C:\\target' --apply" {
		t.Fatalf("apply command = %#v", last)
	}
}
