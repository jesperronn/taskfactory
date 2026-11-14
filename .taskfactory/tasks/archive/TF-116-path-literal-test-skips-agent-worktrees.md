# TF-116: Path literal test skips agent worktrees

## Goal

`TestNoPathLiterals` in `internal/paths` walks the whole checkout, so a stray
agent worktree under `.claude/worktrees` with an older copy of the code fails
`bin/test` even though the product code is fine. Make the test skip
directories that are separate checkouts.

## Dependencies

None

## Scope

- In `internal/paths/literals_test.go`, skip `.claude/worktrees` and
  `.taskfactory/worktrees` while walking.
- Add a case that places a Go file with a forbidden literal under
  `.claude/worktrees/x` and shows the test ignores it, while the same file
  elsewhere is still reported.

## Constraints

Only the test file changes. The set of forbidden literals and the rule for
real source files stay as they are. Do not touch commit signing.

## Success criteria

### C1: Agent worktrees are skipped

Check: go test ./internal/paths -run TestNoPathLiteralsSkipsWorktrees

### C2: The full test suite passes

Check: bin/test

### C3: Lint passes

Check: bin/lint

## Verification

Run each check from the repository root and report each exit code.

## Claim

Owner: haiku-worker-116
Branch: task/TF-116
Worktree: /Users/jesper/src/taskfactory/.taskfactory/worktrees/TF-116
Base commit: 1612aaebd943ebf9c76c6df19ec69252cb71c27e
Started at: 2026-11-14T11:34:48Z
