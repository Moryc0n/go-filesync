package publication

import (
	"testing"

	"filesync/internal/version"
)

const (
	versionOne = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	versionTwo = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	objectOne  = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	objectTwo  = "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"
)

func TestPolicyAllowsOnlyExplicitVersions(t *testing.T) {
	policy := Policy{Grants: []Grant{{Principal: "alice", Versions: []string{versionOne}}}}

	if !policy.AllowsVersion("alice", versionOne, true) {
		t.Fatal("explicitly granted existing version was denied")
	}
	if policy.AllowsVersion("alice", versionTwo, true) {
		t.Fatal("unlisted version was allowed")
	}
	if policy.AllowsVersion("bob", versionOne, true) {
		t.Fatal("version was allowed for the wrong principal")
	}
}

func TestPolicySupportsExistingAndFutureGrants(t *testing.T) {
	existing := Policy{Grants: []Grant{{Principal: "alice", AllExisting: true}}}
	if !existing.AllowsVersion("alice", versionOne, true) {
		t.Fatal("existing version was denied by all-existing grant")
	}
	if existing.AllowsVersion("alice", versionOne, false) {
		t.Fatal("unknown version was allowed by all-existing grant")
	}

	future := Policy{Grants: []Grant{{Principal: "alice", AllFuture: true}}}
	if !future.AllowsVersion("alice", versionOne, true) {
		t.Fatal("existing version was denied by all-future grant")
	}
	if !future.AllowsVersion("alice", versionTwo, false) {
		t.Fatal("future version was denied by all-future grant")
	}
}

func TestPolicyAllowsObjectsOnlyThroughAnAllowedVersion(t *testing.T) {
	policy := Policy{Grants: []Grant{{Principal: "alice", Versions: []string{versionOne}}}}
	snapshot := version.Snapshot{
		Version: versionOne,
		Files:   []version.File{{Path: "a.txt", SHA256: objectOne}},
	}

	if !policy.AllowsObject("alice", snapshot, objectOne) {
		t.Fatal("referenced object was denied")
	}
	if policy.AllowsObject("alice", snapshot, objectTwo) {
		t.Fatal("unreferenced object was allowed")
	}
	if policy.AllowsObject("bob", snapshot, objectOne) {
		t.Fatal("object was allowed for the wrong principal")
	}
}
