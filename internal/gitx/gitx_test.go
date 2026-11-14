package gitx

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"taskfactory/internal/testgit"
)

// newRepo returns a repository whose main branch has one commit holding a.txt.
// The fixture sets its own identity and keeps commit.gpgsign false.
func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := testgit.Init(dir, "user.name", "Test Worker", "user.email", "worker@example.invalid", "commit.gpgsign", "false"); err != nil {
		t.Fatal(err)
	}
	commitFile(t, dir, "a.txt", "one\n", "init")
	return dir
}

// commitFile writes content to name, stages it and commits it with message.
func commitFile(t *testing.T, dir, name, content, message string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := testgit.Git(dir, "add", "--", name); err != nil {
		t.Fatal(err)
	}
	if err := testgit.Git(dir, "commit", "-q", "-m", message); err != nil {
		t.Fatal(err)
	}
}

// headOf returns the commit named by rev, read with a plain git call.
func headOf(t *testing.T, dir, rev string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "rev-parse", rev).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestRunnerImplementsGit(t *testing.T) {
	dir := newRepo(t)
	var g Git = New(dir)
	head, err := g.Head()
	if err != nil {
		t.Fatalf("Head: %v", err)
	}
	if want := headOf(t, dir, "HEAD"); head != want {
		t.Fatalf("Head = %q, want %q", head, want)
	}
}

func TestRunTrimsOutput(t *testing.T) {
	dir := newRepo(t)
	out, err := New(dir).Run("rev-parse", "--verify", "refs/heads/main")
	if err != nil {
		t.Fatal(err)
	}
	if out != headOf(t, dir, "HEAD") {
		t.Fatalf("Run = %q, want the trimmed HEAD commit", out)
	}
}

func TestRunErrorKeepsArgsStderrAndExitCode(t *testing.T) {
	dir := newRepo(t)
	_, err := New(dir).Run("rev-parse", "--verify", "refs/heads/missing")
	if err == nil {
		t.Fatal("Run on a missing ref returned no error")
	}
	var gerr *Error
	if !errors.As(err, &gerr) {
		t.Fatalf("error is %T, want *Error", err)
	}
	if got := strings.Join(gerr.Args, " "); got != "rev-parse --verify refs/heads/missing" {
		t.Fatalf("Args = %q", got)
	}
	if gerr.Stderr == "" {
		t.Fatal("Stderr is empty; want git's message")
	}
	if !strings.HasPrefix(err.Error(), "git rev-parse --verify refs/heads/missing: exit status ") {
		t.Fatalf("Error() = %q", err.Error())
	}
	code, ok := ExitCode(err)
	if !ok || code == 0 {
		t.Fatalf("ExitCode = %d, %v; want a non-zero status", code, ok)
	}
}

func TestExitCodeOfPlainErrors(t *testing.T) {
	if code, ok := ExitCode(nil); ok || code != 0 {
		t.Fatalf("ExitCode(nil) = %d, %v", code, ok)
	}
	if code, ok := ExitCode(errors.New("plain")); ok || code != 0 {
		t.Fatalf("ExitCode(plain) = %d, %v", code, ok)
	}
}

func TestTopLevel(t *testing.T) {
	dir := newRepo(t)
	got, err := New(dir).TopLevel()
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	gotResolved, err := filepath.EvalSymlinks(got)
	if err != nil {
		t.Fatal(err)
	}
	if gotResolved != want {
		t.Fatalf("TopLevel = %q, want %q", got, want)
	}
}

func TestHeadAndVerify(t *testing.T) {
	dir := newRepo(t)
	g := New(dir)
	head, err := g.Head()
	if err != nil {
		t.Fatal(err)
	}
	if len(head) != 40 {
		t.Fatalf("Head = %q, want a full object name", head)
	}
	verified, err := g.Verify("refs/heads/main^{commit}")
	if err != nil {
		t.Fatal(err)
	}
	if verified != head {
		t.Fatalf("Verify = %q, want %q", verified, head)
	}
	if _, err := g.Verify("refs/heads/missing^{commit}"); err == nil {
		t.Fatal("Verify of a missing ref returned no error")
	}
}

func TestRefExists(t *testing.T) {
	dir := newRepo(t)
	g := New(dir)
	ok, err := g.RefExists("refs/heads/main")
	if err != nil || !ok {
		t.Fatalf("RefExists(main) = %v, %v; want true, nil", ok, err)
	}
	ok, err = g.RefExists("refs/heads/missing")
	if err != nil || ok {
		t.Fatalf("RefExists(missing) = %v, %v; want false, nil", ok, err)
	}
}

func TestIsTracked(t *testing.T) {
	dir := newRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "loose.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	g := New(dir)
	ok, err := g.IsTracked("a.txt")
	if err != nil || !ok {
		t.Fatalf("IsTracked(a.txt) = %v, %v; want true, nil", ok, err)
	}
	ok, err = g.IsTracked("loose.txt")
	if err != nil || ok {
		t.Fatalf("IsTracked(loose.txt) = %v, %v; want false, nil", ok, err)
	}
}

func TestCurrentBranch(t *testing.T) {
	dir := newRepo(t)
	g := New(dir)
	branch, err := g.CurrentBranch()
	if err != nil || branch != "main" {
		t.Fatalf("CurrentBranch = %q, %v; want main", branch, err)
	}
	if err := testgit.Git(dir, "checkout", "-q", "--detach"); err != nil {
		t.Fatal(err)
	}
	branch, err = g.CurrentBranch()
	if err != nil || branch != "" {
		t.Fatalf("CurrentBranch when detached = %q, %v; want empty", branch, err)
	}
}

func TestPorcelain(t *testing.T) {
	dir := newRepo(t)
	g := New(dir)
	out, err := g.Porcelain()
	if err != nil || out != "" {
		t.Fatalf("Porcelain on a clean tree = %q, %v", out, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err = g.Porcelain()
	if err != nil || out != "?? new.txt" {
		t.Fatalf("Porcelain = %q, %v; want ?? new.txt", out, err)
	}
	out, err = g.Porcelain("a.txt")
	if err != nil || out != "" {
		t.Fatalf("Porcelain limited to a.txt = %q, %v; want empty", out, err)
	}
}

func TestWorktreeAddListRemovePrune(t *testing.T) {
	dir := newRepo(t)
	g := New(dir)
	if err := testgit.Git(dir, "branch", "feature", "main"); err != nil {
		t.Fatal(err)
	}
	wt := filepath.Join(t.TempDir(), "wt")
	if err := g.WorktreeAdd(wt, "feature"); err != nil {
		t.Fatalf("WorktreeAdd: %v", err)
	}
	list, err := g.WorktreeList()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(list, "branch refs/heads/feature") {
		t.Fatalf("WorktreeList missing feature:\n%s", list)
	}
	if err := g.WorktreeRemove(wt, false); err != nil {
		t.Fatalf("WorktreeRemove: %v", err)
	}
	if _, err := os.Stat(wt); !os.IsNotExist(err) {
		t.Fatalf("worktree directory still exists: %v", err)
	}
	if err := g.WorktreePrune(); err != nil {
		t.Fatalf("WorktreePrune: %v", err)
	}
}

func TestWorktreeRemoveForceDropsDirtyWorktree(t *testing.T) {
	dir := newRepo(t)
	g := New(dir)
	if err := testgit.Git(dir, "branch", "feature", "main"); err != nil {
		t.Fatal(err)
	}
	wt := filepath.Join(t.TempDir(), "wt")
	if err := g.WorktreeAdd(wt, "feature"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt, "dirty.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := g.WorktreeRemove(wt, false); err == nil {
		t.Fatal("WorktreeRemove without force removed a dirty worktree")
	}
	if err := g.WorktreeRemove(wt, true); err != nil {
		t.Fatalf("WorktreeRemove with force: %v", err)
	}
}

func TestBranchDelete(t *testing.T) {
	dir := newRepo(t)
	g := New(dir)
	if err := testgit.Git(dir, "branch", "soft", "main"); err != nil {
		t.Fatal(err)
	}
	if err := g.BranchDelete("soft", false); err != nil {
		t.Fatalf("BranchDelete -d: %v", err)
	}
	if ok, _ := g.RefExists("refs/heads/soft"); ok {
		t.Fatal("soft still exists after -d")
	}
	if err := testgit.Git(dir, "branch", "hard", "main"); err != nil {
		t.Fatal(err)
	}
	if err := g.BranchDelete("hard", true); err != nil {
		t.Fatalf("BranchDelete -D: %v", err)
	}
	if err := g.BranchDelete("hard", true); err == nil {
		t.Fatal("BranchDelete of a missing branch returned no error")
	}
}

func TestIsAncestor(t *testing.T) {
	dir := newRepo(t)
	g := New(dir)
	base := headOf(t, dir, "HEAD")
	if err := testgit.Git(dir, "checkout", "-q", "-b", "feature"); err != nil {
		t.Fatal(err)
	}
	commitFile(t, dir, "b.txt", "two\n", "feature")
	feature := headOf(t, dir, "HEAD")

	ok, err := g.IsAncestor(base, feature)
	if err != nil || !ok {
		t.Fatalf("IsAncestor(base, feature) = %v, %v; want true, nil", ok, err)
	}
	ok, err = g.IsAncestor(feature, base)
	if err != nil || ok {
		t.Fatalf("IsAncestor(feature, base) = %v, %v; want false, nil", ok, err)
	}
	if _, err := g.IsAncestor("refs/heads/missing", feature); err == nil {
		t.Fatal("IsAncestor with a missing revision returned no error")
	}
}

func TestFFMerge(t *testing.T) {
	dir := newRepo(t)
	g := New(dir)
	if err := testgit.Git(dir, "checkout", "-q", "-b", "feature"); err != nil {
		t.Fatal(err)
	}
	commitFile(t, dir, "b.txt", "two\n", "feature")
	feature := headOf(t, dir, "HEAD")
	if err := testgit.Git(dir, "checkout", "-q", "main"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.FFMerge("feature"); err != nil {
		t.Fatalf("FFMerge: %v", err)
	}
	if head, _ := g.Head(); head != feature {
		t.Fatalf("after FFMerge HEAD = %q, want %q", head, feature)
	}

	if err := testgit.Git(dir, "checkout", "-q", "-b", "diverged"); err != nil {
		t.Fatal(err)
	}
	commitFile(t, dir, "c.txt", "three\n", "diverged")
	if err := testgit.Git(dir, "checkout", "-q", "main"); err != nil {
		t.Fatal(err)
	}
	commitFile(t, dir, "d.txt", "four\n", "main moves")
	if _, err := g.FFMerge("diverged"); err == nil {
		t.Fatal("FFMerge of a diverged branch returned no error")
	}
}

func TestChangedAndUntrackedFiles(t *testing.T) {
	dir := newRepo(t)
	g := New(dir)
	base := headOf(t, dir, "HEAD")
	commitFile(t, dir, "a.txt", "changed\n", "edit a")
	commitFile(t, dir, "b.txt", "new\n", "add b")
	if err := os.WriteFile(filepath.Join(dir, "u.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	changed, err := g.ChangedFiles(base)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(changed, ","); got != "a.txt,b.txt" {
		t.Fatalf("ChangedFiles = %q, want a.txt,b.txt", got)
	}
	untracked, err := g.UntrackedFiles()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(untracked, ","); got != "u.txt" {
		t.Fatalf("UntrackedFiles = %q, want u.txt", got)
	}
	if _, err := g.ChangedFiles("refs/heads/missing"); err == nil {
		t.Fatal("ChangedFiles with a missing base returned no error")
	}
}

func TestNoSigningOverride(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	banned := []string{"no-gpg-sign", "gpgsign"}
	checked := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		checked++
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, word := range banned {
			if strings.Contains(string(data), word) {
				t.Errorf("%s contains %q; gitx must never override signing", name, word)
			}
		}
	}
	if checked == 0 {
		t.Fatal("found no non-test Go files to check")
	}
}

func TestOutputIsUntrimmed(t *testing.T) {
	dir := newRepo(t)
	out, err := New(dir).Output("rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if want := headOf(t, dir, "HEAD") + "\n"; out != want {
		t.Fatalf("Output = %q, want the raw stdout %q", out, want)
	}
}

func TestCombinedKeepsStdoutAndStderr(t *testing.T) {
	dir := newRepo(t)
	// Nothing is staged, so commit prints its message on stdout and exits 1.
	out, err := New(dir).Combined("commit", "-m", "empty")
	if err == nil {
		t.Fatal("Combined of an empty commit returned no error")
	}
	if !strings.Contains(out, "nothing to commit") {
		t.Fatalf("Combined output = %q, want git's stdout message", out)
	}
	var gerr *Error
	if !errors.As(err, &gerr) {
		t.Fatalf("error is %T, want *Error", err)
	}
	if !strings.Contains(gerr.Stderr, "nothing to commit") || strings.HasSuffix(gerr.Stderr, "\n") {
		t.Fatalf("Stderr = %q, want the trimmed combined output", gerr.Stderr)
	}
	if got, want := err.Error(), "git commit -m empty: exit status 1: "+gerr.Stderr; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	ok, err := New(dir).Combined("rev-parse", "HEAD")
	if err != nil || ok != headOf(t, dir, "HEAD")+"\n" {
		t.Fatalf("Combined success = %q, %v", ok, err)
	}
}

func TestWithTraceSeesEveryCommand(t *testing.T) {
	dir := newRepo(t)
	var seen [][]string
	g := New(dir).WithTrace(func(args []string) { seen = append(seen, args) })
	if _, err := g.Run("rev-parse", "HEAD"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Combined("status", "--porcelain"); err != nil {
		t.Fatal(err)
	}
	if _, err := New(dir).Run("rev-parse", "HEAD"); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || strings.Join(seen[0], " ") != "rev-parse HEAD" || strings.Join(seen[1], " ") != "status --porcelain" {
		t.Fatalf("trace = %q, want the two traced commands only", seen)
	}
}

func TestShortErrorAndUnderlying(t *testing.T) {
	dir := newRepo(t)
	_, err := New(dir).Run("rev-parse", "--verify", "refs/heads/missing")
	if err == nil {
		t.Fatal("missing ref returned no error")
	}
	short := ShortError(err)
	if !strings.HasPrefix(short.Error(), "git rev-parse: exit status ") {
		t.Fatalf("ShortError = %q, want the first argument only", short.Error())
	}
	if code, ok := ExitCode(short); !ok || code == 0 {
		t.Fatalf("ExitCode through ShortError = %d, %v", code, ok)
	}
	if got := Underlying(err).Error(); !strings.HasPrefix(got, "exit status ") {
		t.Fatalf("Underlying = %q, want the exit status", got)
	}
	plain := errors.New("plain")
	if ShortError(plain) != plain || Underlying(plain) != plain {
		t.Fatal("non-git errors must pass through unchanged")
	}
}

// productGoFiles lists the non-test Go files under cmd and internal, outside
// the gitx package, relative to the repository root.
func productGoFiles(t *testing.T) []string {
	t.Helper()
	root := filepath.Join("..", "..")
	var files []string
	for _, dir := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "gitx" {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

// TestNoRawGitExec fails when product code outside gitx starts git itself. It
// runs the same match as: grep -rn --include=*.go --exclude=*_test.go
// 'exec.Command("git"' cmd internal --exclude-dir=gitx
func TestNoRawGitExec(t *testing.T) {
	var hits []string
	for _, path := range productGoFiles(t) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.Contains(line, `exec.Command("git"`) {
				hits = append(hits, fmt.Sprintf("%s:%d", path, i+1))
			}
		}
	}
	if len(hits) > 0 {
		t.Fatalf("product code runs git outside internal/gitx:\n%s", strings.Join(hits, "\n"))
	}
}

// TestNoPrivateGitWrapper fails when a non-test file outside gitx declares one
// of the helpers that used to wrap git.
func TestNoPrivateGitWrapper(t *testing.T) {
	banned := map[string]bool{"runGit": true, "git": true, "gitOut": true, "gitOutputErr": true, "gitExitCode": true}
	fset := token.NewFileSet()
	var hits []string
	for _, path := range productGoFiles(t) {
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Recv == nil && banned[fn.Name.Name] {
				hits = append(hits, path+": func "+fn.Name.Name)
			}
		}
	}
	if len(hits) > 0 {
		t.Fatalf("private git wrappers remain:\n%s", strings.Join(hits, "\n"))
	}
}
