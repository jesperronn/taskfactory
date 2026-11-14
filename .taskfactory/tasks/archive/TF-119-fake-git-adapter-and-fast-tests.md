# TF-119: Add a fake gitx adapter and use it in tests that need no real git

## Goal

A fake `gitx.Git` implementation lets tests that only exercise decision logic
run without spawning git, which cuts the Go test wall time. Tests that prove
real git behaviour keep using real repositories.

## Dependencies

None

## Scope

Task 3 of 3. Add `internal/gitx/gitxtest` with a `Fake` that implements
`gitx.Git`, records calls, and returns scripted results and errors by method.
Convert tests in `internal/claim`, `fail`, `integrate`, `promote`, `requeue`,
`verify`, `work` and `cmd/taskfactory` that only check branching on git
results, such as error rollback, rejection paths and message text, to use the
fake. Keep real-git tests for integration, merge, worktree and rebase
behaviour.

Baseline measured on 2026-11-14 on an idle-ish machine: `go test ./...`
took 62s wall (user 50s, sys 100s), led by `internal/integrate` 57s,
`cmd/taskfactory` 42s, `requeue` 41s, `fail` 33s, `verify` 32s. Measure
`go test -count=1 ./...` three times before and three after, and report
the median of each with the machine load. Wall time on a loaded machine
varies, so state the bound as the ratio of per-package CPU time
(`user` plus `sys`) before and after, and a count of tests converted.
`TestFakeAdoptedInThreePackages` fails when fewer than three packages
have test files that import `gitxtest`, or when fewer than 30 tests in
all use the fake instead of real git. Do not claim a wall-time target that the measurement
does not show.

## Constraints

- Task order: TF-117 then TF-118 must be integrated first; this is task 3 of
  3. Dependencies lists archived tasks only, so the order is stated here.
- Do not delete, skip or weaken any test. A converted test asserts the same
  outcome; where it moves to the fake, keep a real-git test of the same path
  unless the path is pure branching.
- Fixtures that use real git keep `commit.gpgsign=false`. Product code and the
  fake never pass `--no-gpg-sign` or any signing override.
- Behaviour must not change. Report the converted tests by name.
- Run `gofmt`, `go vet` and `bin/lint` on the touched files.

## Success criteria

### C1: the fake satisfies the interface

Check: go test ./internal/gitx/... -run TestFakeImplementsGit -count=1

### C2: no product code runs git outside gitx

Check: go test ./internal/gitx -run TestNoRawGitExec -count=1

### C3: tests in at least three packages use the fake, at least 30 in all

Check: go test ./internal/gitx -run TestFakeAdoptedInThreePackages -count=1

### C4: the full test suite passes

Check: bin/test

### C5: lint passes

Check: bin/lint

## Verification

Run each check from the repository root and report its exact command and exit
code. Paste the three before and three after timings with the CPU-time ratio
and the list of converted tests.

## Claim

Owner: haiku-worker-119
Branch: task/TF-119
Worktree: /Users/jesper/src/taskfactory/.taskfactory/worktrees/TF-119
Base commit: 81ed3f220816a7927f9480deb340c0f5cb38c280
Started at: 2026-11-14T12:04:56Z

## Closure

Dropped by the owner and not merged. The worker built a fake git adapter and
converted 17 tests, but the measured gain was small: about 9% less CPU
(median 151.1 s before, 136.8 s after) over three runs each, within load
noise, and 17 of the 30 required tests were converted. The internal/gitx
extraction itself landed in TF-117 and TF-118.
