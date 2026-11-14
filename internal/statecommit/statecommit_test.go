package statecommit

import (
	"strings"
	"testing"
)

// TestCommitErrorNamesTheFirstGitArgument pins the message Commit returns when
// git add fails outside a repository. Integrate prints it as its commit error.
func TestCommitErrorNamesTheFirstGitArgument(t *testing.T) {
	err := Commit(t.TempDir(), []string{"chore: test"}, []string{"a.md"})
	if err == nil || !strings.HasPrefix(err.Error(), "git add: exit status 128: ") {
		t.Fatalf("Commit error = %v, want the git add message", err)
	}
}
