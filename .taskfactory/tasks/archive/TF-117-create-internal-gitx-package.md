# TF-117: Create internal/gitx with shared git primitives and an interface

## Goal

A new `internal/gitx` package holds the one implementation of every git
primitive that product code uses, behind a small `Git` interface and a
`New(dir)` constructor that runs the real `git` binary. Nothing else moves in
this task; later tasks migrate callers. Behaviour of the CLI does not change.

## Dependencies

None

## Scope

Fact base measured on 2026-11-14 with grep. Product code has 12
`exec.Command("git"` sites in 9 packages: `cmd/taskfactory/main.go` (2),
`internal/claim`, `fail`, `integrate`, `promote`, `requeue`, `statecommit`,
`work` (1 each) and `internal/verify` (3). Eight private wrappers exist
(`runGit`, `git`, `gitOut`, `gitOutputErr`, `statecommit.Git`), each running
`git -C <dir> <args>`. They reach about 65 call sites with about 28 distinct
subcommand and flag shapes, for example `rev-parse --verify`,
`ls-files --error-unmatch`, `diff --cached`, `worktree list|add|remove|prune`,
`branch --show-current|-d|-D`, `status --porcelain`, `merge-base
--is-ancestor`, `merge --ff-only`, `rebase [--abort]`, `show-ref --verify`,
`rev-list --count`, `check-ref-format`, `cat-file -e`, `check-ignore -q`.

Create `internal/gitx` with a `Runner` type that runs
`git -C <dir> <args>` and returns trimmed output and an error that keeps the
exit code, plus typed helpers for the primitives above, for example
`TopLevel`, `Head`, `RefExists`, `IsTracked`, `CurrentBranch`, `Porcelain`,
`WorktreeList`, `WorktreeAdd`, `WorktreeRemove`, `IsAncestor`, `FFMerge`,
`ChangedFiles` and `UntrackedFiles`. The `Git` interface lists exactly the
methods that product code needs, so a fake can implement it later. Add
`ExitCode(err) (int, bool)` replacing `claim.gitExitCode`.
`TestNoSigningOverride` fails if a non-test file in `internal/gitx` holds
`no-gpg-sign` or `gpgsign`. Each helper has a unit test against a real
temporary repository, built with `internal/testgit`.

## Constraints

- Task order: this is task 1 of 3; TF-118 follows it and TF-119 follows that.
  Do not start TF-118 or TF-119 here.
- Add `internal/gitx` only. Do not edit any other package in this task.
- Product code must never pass `--no-gpg-sign`, `commit.gpgsign` or any other
  signing override. `Commit` helpers rely on the owner's git configuration.
- Test fixtures keep `commit.gpgsign=false`, set by the fixture, not gitx.
- Keep the output and error text of each helper identical to the wrapper it
  will replace, so later tasks change no message.
- Use only the standard library. Run `gofmt` and `go vet` on `internal/gitx`.

## Success criteria

### C1: gitx exposes a Git interface and a real runner

Check: go test ./internal/gitx -run TestRunnerImplementsGit -count=1

### C2: every primitive has a test against a real repository

Check: go test ./internal/gitx -count=1

### C3: gitx never passes a signing override

Check: go test ./internal/gitx -run TestNoSigningOverride -count=1

### C4: the full test suite passes

Check: bin/test

### C5: lint passes

Check: bin/lint

## Verification

Run each check from the repository root and report its exact command and exit
code. Also run `go test ./... -count=1` and report that it passes unchanged,
since no other package is edited. Paste the output excerpt for C1 and C2.

## Claim

Owner: haiku-worker-117
Branch: task/TF-117
Worktree: /Users/jesper/src/taskfactory/.taskfactory/worktrees/TF-117
Base commit: f51cd6f1b953729ca8a27116125306d70d98994d
Started at: 2026-11-14T11:40:31Z
