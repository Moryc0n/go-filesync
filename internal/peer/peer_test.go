package peer

import (
	"errors"
	"reflect"
	"testing"
)

var errTailscaleUnavailable = errors.New("tailscale unavailable")

func TestCheckCommandsUseTailscaleAndSSH(t *testing.T) {
	commands, err := Commands("laptop-b")
	if err != nil {
		t.Fatal(err)
	}

	want := []Command{
		{Name: "tailscale", Args: []string{"ping", "--timeout=5s", "laptop-b"}},
		{Name: "ssh", Args: []string{"-o", "BatchMode=yes", "-o", "ConnectTimeout=5", "laptop-b", "echo", "filesync-peer-ok"}},
	}
	if !reflect.DeepEqual(commands, want) {
		t.Fatalf("commands = %#v, want %#v", commands, want)
	}
}

func TestCommandsRejectBlankHost(t *testing.T) {
	if _, err := Commands(" "); err == nil {
		t.Fatal("expected blank host to be rejected")
	}
}

func TestCheckStopsAfterTailscaleFailure(t *testing.T) {
	var got []Command
	checkErr := Check("laptop-b", func(command Command) error {
		got = append(got, command)
		return errTailscaleUnavailable
	})
	if checkErr == nil {
		t.Fatal("expected check failure")
	}
	if len(got) != 1 || got[0].Name != "tailscale" {
		t.Fatalf("commands after failure = %#v, want only tailscale", got)
	}
}
