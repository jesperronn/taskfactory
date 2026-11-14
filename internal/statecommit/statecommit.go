// Package statecommit commits task moves into an external state directory that
// is itself a git repository. It runs plain git with the owner's configuration:
// signing and identity are never overridden.
package statecommit

import (
	"path/filepath"
	"strings"

	"taskfactory/internal/gitx"
	"taskfactory/internal/paths"
)

// IsRepo reports whether the layout's state root is its own git repository:
// state is outside the project and its top level is the state root itself.
func IsRepo(l paths.Layout) bool {
	if !l.External() {
		return false
	}
	out, err := gitx.New(l.State).Output("rev-parse", "--path-format=absolute", "--show-toplevel")
	if err != nil {
		return false
	}
	return samePath(strings.TrimSpace(out), l.State)
}

// GitRoot is the directory where task moves are committed: the project in the
// default layout, the state repository for an external one, and "" for a plain
// external folder, which gets renames only.
func GitRoot(l paths.Layout) string {
	if !l.External() {
		return l.Project
	}
	if IsRepo(l) {
		return l.State
	}
	return ""
}

// Tracked reports whether rel is tracked in the state repository.
func Tracked(stateRoot, rel string) bool {
	tracked, err := gitx.New(stateRoot).IsTracked(rel)
	return err == nil && tracked
}

// Staged returns the paths staged in the state repository's index.
func Staged(stateRoot string) (string, error) {
	out, err := gitx.New(stateRoot).Output("diff", "--cached", "--name-only")
	return strings.TrimSpace(out), gitx.ShortError(err)
}

// Commit stages the given paths and commits only their contents. Each message
// becomes one -m paragraph. Failures name the git command, as they always have.
func Commit(stateRoot string, messages, stage []string) error {
	git := gitx.New(stateRoot)
	if _, err := git.Output(append([]string{"add", "--all", "--"}, stage...)...); err != nil {
		return gitx.ShortError(err)
	}
	args := []string{"commit", "--quiet", "--only"}
	for _, m := range messages {
		args = append(args, "-m", m)
	}
	if _, err := git.Output(append(append(args, "--"), stage...)...); err != nil {
		_, _ = git.Output(append([]string{"reset", "-q", "--"}, stage...)...)
		return gitx.ShortError(err)
	}
	return nil
}

func samePath(a, b string) bool {
	ra, e1 := filepath.EvalSymlinks(a)
	rb, e2 := filepath.EvalSymlinks(b)
	if e1 != nil || e2 != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return ra == rb
}
