// Package gitx is the one implementation of the git primitives that product
// code uses. Every call runs the real git binary as git -C <dir> <args>.
//
// Product code depends on the Git interface, not on Runner, so a test double
// can stand in for git where a test only checks decisions made from git
// results. Runner never adds or removes a signing option: commits use the
// owner's git configuration as it is.
package gitx

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Git lists the git operations that product code performs. Runner implements
// it. Each method runs against the directory the Git value was built for.
type Git interface {
	// Run runs git with args and returns its trimmed stdout.
	Run(args ...string) (string, error)
	// TopLevel returns the absolute top-level directory of the working tree.
	TopLevel() (string, error)
	// Head returns the commit that HEAD names.
	Head() (string, error)
	// Verify resolves rev to a single object name, as rev-parse --verify does.
	Verify(rev string) (string, error)
	// RefExists reports whether the fully qualified ref exists.
	RefExists(ref string) (bool, error)
	// IsTracked reports whether path is tracked in the index.
	IsTracked(path string) (bool, error)
	// CurrentBranch returns the checked-out branch, or "" when HEAD is detached.
	CurrentBranch() (string, error)
	// Porcelain returns status --porcelain output, limited to paths when given.
	Porcelain(paths ...string) (string, error)
	// WorktreeList returns worktree list --porcelain output.
	WorktreeList() (string, error)
	// WorktreeAdd checks ref out into a new worktree at path.
	WorktreeAdd(path, ref string) error
	// WorktreeRemove removes the worktree at path, forcing it when force is set.
	WorktreeRemove(path string, force bool) error
	// WorktreePrune removes administrative data for missing worktrees.
	WorktreePrune() error
	// BranchDelete deletes branch name, forcing it when force is set.
	BranchDelete(name string, force bool) error
	// IsAncestor reports whether ancestor is an ancestor of descendant.
	IsAncestor(ancestor, descendant string) (bool, error)
	// FFMerge fast-forwards the current branch to ref.
	FFMerge(ref string) (string, error)
	// ChangedFiles lists the paths that differ between base and the working
	// tree, as diff --name-only does.
	ChangedFiles(base string) ([]string, error)
	// UntrackedFiles lists untracked files that are not ignored.
	UntrackedFiles() ([]string, error)
}

// Runner runs git in one directory. Build it with New.
type Runner struct {
	dir   string
	trace func(args []string)
}

var _ Git = (*Runner)(nil)

// New returns a Runner that runs git -C dir.
func New(dir string) *Runner {
	return &Runner{dir: dir}
}

// Error reports a failed git command. It keeps the arguments, the underlying
// error (an *exec.ExitError when git exited non-zero) and the trimmed stderr.
type Error struct {
	Args   []string
	Err    error
	Stderr string
}

// Error formats the failure as "git <args>: <err>: <stderr>".
func (e *Error) Error() string {
	return fmt.Sprintf("git %s: %v: %s", strings.Join(e.Args, " "), e.Err, e.Stderr)
}

// Unwrap returns the underlying error, so errors.As finds the exit status.
func (e *Error) Unwrap() error {
	return e.Err
}

// ExitCode returns the exit status carried by err, and false when err does not
// come from a command that exited with a status.
func ExitCode(err error) (int, bool) {
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return 0, false
	}
	return exit.ExitCode(), true
}

// WithTrace returns a copy of r that calls fn with the arguments of every git
// command before it runs. Product code uses it to write --verbose lines.
func (r *Runner) WithTrace(fn func(args []string)) *Runner {
	c := *r
	c.trace = fn
	return &c
}

// command builds git -C dir args and reports the arguments to the trace hook.
func (r *Runner) command(args ...string) *exec.Cmd {
	if r.trace != nil {
		r.trace(args)
	}
	return exec.Command("git", append([]string{"-C", r.dir}, args...)...)
}

// output runs git and returns its raw stdout. Failures are *Error values.
func (r *Runner) output(args ...string) ([]byte, error) {
	cmd := r.command(args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return stdout.Bytes(), &Error{Args: args, Err: err, Stderr: strings.TrimSpace(stderr.String())}
	}
	return stdout.Bytes(), nil
}

// Run runs git with args and returns its stdout with surrounding space trimmed.
func (r *Runner) Run(args ...string) (string, error) {
	out, err := r.output(args...)
	return strings.TrimSpace(string(out)), err
}

// Output runs git and returns its stdout exactly as git wrote it, without
// trimming. Failures are *Error values carrying the trimmed stderr.
func (r *Runner) Output(args ...string) (string, error) {
	out, err := r.output(args...)
	return string(out), err
}

// Combined runs git and returns its stdout and stderr together, exactly as
// git wrote them, without trimming. A failure is an *Error whose Stderr holds
// the trimmed combined output.
func (r *Runner) Combined(args ...string) (string, error) {
	out, err := r.command(args...).CombinedOutput()
	if err != nil {
		return string(out), &Error{Args: args, Err: err, Stderr: strings.TrimSpace(string(out))}
	}
	return string(out), nil
}

// ShortError restates a *Error as "git <first argument>: <err>: <stderr>",
// the form some packages printed before they used gitx. The underlying error
// stays reachable with errors.Is and errors.As. Other errors pass through.
func ShortError(err error) error {
	var gerr *Error
	if !errors.As(err, &gerr) || len(gerr.Args) == 0 {
		return err
	}
	return fmt.Errorf("git %s: %w: %s", gerr.Args[0], gerr.Err, gerr.Stderr)
}

// Underlying returns the error a *Error wraps, such as the exit status without
// the git command text. Other errors are returned unchanged.
func Underlying(err error) error {
	var gerr *Error
	if errors.As(err, &gerr) {
		return gerr.Err
	}
	return err
}

// TopLevel returns the absolute top-level directory of the working tree.
func (r *Runner) TopLevel() (string, error) {
	return r.Run("rev-parse", "--path-format=absolute", "--show-toplevel")
}

// Head returns the commit that HEAD names.
func (r *Runner) Head() (string, error) {
	return r.Run("rev-parse", "HEAD")
}

// Verify resolves rev to a single object name.
func (r *Runner) Verify(rev string) (string, error) {
	return r.Run("rev-parse", "--verify", rev)
}

// RefExists reports whether the fully qualified ref exists. A missing ref
// yields false and no error.
func (r *Runner) RefExists(ref string) (bool, error) {
	_, err := r.Run("show-ref", "--verify", "--quiet", ref)
	if code, ok := ExitCode(err); ok && code == 1 {
		return false, nil
	}
	return err == nil, err
}

// IsTracked reports whether path is tracked in the index. An untracked path
// yields false and no error.
func (r *Runner) IsTracked(path string) (bool, error) {
	_, err := r.Run("ls-files", "--error-unmatch", "--", path)
	if code, ok := ExitCode(err); ok && code == 1 {
		return false, nil
	}
	return err == nil, err
}

// CurrentBranch returns the checked-out branch, or "" when HEAD is detached.
func (r *Runner) CurrentBranch() (string, error) {
	return r.Run("branch", "--show-current")
}

// Porcelain returns status --porcelain output, limited to paths when given.
func (r *Runner) Porcelain(paths ...string) (string, error) {
	args := []string{"status", "--porcelain"}
	if len(paths) > 0 {
		args = append(append(args, "--"), paths...)
	}
	return r.Run(args...)
}

// WorktreeList returns worktree list --porcelain output.
func (r *Runner) WorktreeList() (string, error) {
	return r.Run("worktree", "list", "--porcelain")
}

// WorktreeAdd checks ref out into a new worktree at path.
func (r *Runner) WorktreeAdd(path, ref string) error {
	_, err := r.Run("worktree", "add", path, ref)
	return err
}

// WorktreeRemove removes the worktree at path, forcing it when force is set.
func (r *Runner) WorktreeRemove(path string, force bool) error {
	args := []string{"worktree", "remove"}
	if force {
		args = append(args, "--force")
	}
	_, err := r.Run(append(args, path)...)
	return err
}

// WorktreePrune removes administrative data for missing worktrees.
func (r *Runner) WorktreePrune() error {
	_, err := r.Run("worktree", "prune")
	return err
}

// BranchDelete deletes branch name, forcing it when force is set.
func (r *Runner) BranchDelete(name string, force bool) error {
	flag := "-d"
	if force {
		flag = "-D"
	}
	_, err := r.Run("branch", flag, name)
	return err
}

// IsAncestor reports whether ancestor is an ancestor of descendant. A
// non-ancestor yields false and no error.
func (r *Runner) IsAncestor(ancestor, descendant string) (bool, error) {
	_, err := r.Run("merge-base", "--is-ancestor", ancestor, descendant)
	if code, ok := ExitCode(err); ok && code == 1 {
		return false, nil
	}
	return err == nil, err
}

// FFMerge fast-forwards the current branch to ref.
func (r *Runner) FFMerge(ref string) (string, error) {
	return r.Run("merge", "--ff-only", ref)
}

// ChangedFiles lists the paths that differ between base and the working tree.
func (r *Runner) ChangedFiles(base string) ([]string, error) {
	out, err := r.output("diff", "--name-only", "-z", base, "--")
	if err != nil {
		return nil, err
	}
	return splitNUL(out), nil
}

// UntrackedFiles lists untracked files that are not ignored.
func (r *Runner) UntrackedFiles() ([]string, error) {
	out, err := r.output("ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	return splitNUL(out), nil
}

// splitNUL splits NUL-terminated git output into its non-empty names.
func splitNUL(out []byte) []string {
	var names []string
	for _, name := range bytes.Split(out, []byte{0}) {
		if len(name) > 0 {
			names = append(names, string(name))
		}
	}
	return names
}
