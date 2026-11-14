# TF-118: Move every package's git helper onto internal/gitx

## Goal

All product git calls go through `internal/gitx`. The private wrappers in
nine packages are deleted, and no `exec.Command("git"` remains in product
code outside `internal/gitx`. CLI behaviour, messages and exit codes do not
change.

## Dependencies

None

## Scope

Task 2 of 3. Replace each private helper and each direct call with gitx:
`cmd/taskfactory/main.go` (2 direct `rev-parse --show-toplevel`),
`internal/claim` (`runGit`, `gitExitCode`), `internal/fail` (`git`),
`internal/integrate` (`git`, `gitOutputErr`), `internal/promote` (`git`),
`internal/requeue` (`git`), `internal/statecommit` (`Git`, `GitRoot`),
`internal/verify` (`git` and 2 direct calls) and `internal/work` (`gitOut`).
Measure the numbers again with grep before starting and report any drift from
12 `exec.Command("git"` sites, 8 wrappers and about 65 call sites.

Add two tests to `internal/gitx` that walk the repository. `TestNoRawGitExec`
fails on any match of this grep, run from the repository root:
`grep -rn --include=*.go --exclude=*_test.go 'exec.Command("git"' cmd
internal --exclude-dir=gitx`. `TestNoPrivateGitWrapper` fails when a
non-test file outside gitx declares `runGit`, `git`, `gitOut`,
`gitOutputErr` or `gitExitCode`.

Test files may keep their own `runGit` fixture helpers in this task; task 3
reworks them. Move code in small steps, one package per commit, and run that
package's tests after each step.

## Constraints

- Task order: TF-117 must be integrated first; this is task 2 of 3 and
  TF-119 follows it. Dependencies lists archived tasks only, so the order is
  stated here. Do not start this task before TF-117 is archived.
- Behaviour must not change. Do not delete, skip or weaken any test, and do
  not change what a test asserts.
- Product code must never pass `--no-gpg-sign` or a signing override.
  Fixtures keep `commit.gpgsign=false`.
- If gitx lacks a primitive a caller needs, add it to gitx with a test.
- Error text and exit codes stay identical; compare with the old wrappers.
- The old wrappers differ in output and error format: some return untrimmed
  stdout, some combined stdout and stderr, and the error text names either
  the first argument or all arguments. gitx trims output and keeps stderr in
  `gitx.Error`. Add a combined-output helper with a test, and make each
  migrated caller format its error from the `gitx.Error` fields so its text
  is unchanged. Add a test per caller that pins that text.
- `gitx.RefExists`, `IsTracked` and `IsAncestor` return false with no error
  on exit status 1. Check every caller that treated all errors alike.
- Remove `claim.gitExitCode` and use `gitx.ExitCode`.
- Run `gofmt`, `go vet` and `bin/lint` on the touched files.

## Success criteria

### C1: no product code runs git outside gitx

Check: go test ./internal/gitx -run TestNoRawGitExec -count=1

### C2: no private git wrapper remains in product code

Check: go test ./internal/gitx -run TestNoPrivateGitWrapper -count=1

### C3: package tests pass for every migrated package

Check: go test -count=1 ./cmd/... ./internal/...

### C4: the full test suite passes

Check: bin/test

### C5: lint passes

Check: bin/lint

## Verification

Run each check from the repository root and report its exact command and exit
code. Report the grep counts before and after. State which tests were
unchanged by listing `git diff --stat` for `*_test.go` files.

## Claim

Owner: haiku-worker-118
Branch: task/TF-118
Worktree: /Users/jesper/src/taskfactory/.taskfactory/worktrees/TF-118
Base commit: 5886f044bd10dae2630072824eb7f6b6ae4587e3
Started at: 2026-11-14T11:47:54Z
