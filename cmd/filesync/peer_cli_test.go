package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestPeerCheckCLIReportsReachablePeer(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runWithPeerChecker([]string{"peer", "check", "laptop-b"}, &stdout, &stderr, func(host string) error {
		if host != "laptop-b" {
			t.Fatalf("host = %q, want laptop-b", host)
		}
		return nil
	})
	if code != 0 || stdout.String() != "Peer reachable: laptop-b\n" || stderr.Len() != 0 {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestPeerCheckCLIReportsFailure(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runWithPeerChecker([]string{"peer", "check", "laptop-b"}, &stdout, &stderr, func(string) error {
		return errors.New("ssh unavailable")
	})
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "peer check failed: ssh unavailable") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestPeerCheckCLIRejectsInvalidArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"peer", "check"}, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), "usage: filesync peer check <host>") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}
