# TF-121: Run shell tests in parallel in bin/test

## Goal

Make plain `bin/test` faster by running the `bin/*.test.sh` files in parallel,
with the same tests selected and the same pass or fail result. A timing
investigation measured the serial shell phase at about 55s and about 23s with
eight parallel jobs. That machine was loaded, so re-measure before and after.

## Dependencies

None

## Scope

1. In `bin/test`, run the selected shell test files with a bounded number of
   parallel jobs when `--budget` is not set. Make the job count a small default
   that an environment variable can override.
2. Buffer each file's output and print it in file order, so a failure still
   names its file and the log stays readable.
3. Keep `--budget` and `--verbose` serial, because parallel load would distort
   the per-case `[TIME]` limits.
4. Check that every shell test is hermetic under parallel runs: no shared
   `$HOME`, ports, fixed temp paths or build cache writes. Fix any test that is
   not, in its own file.
5. Add a case to `bin/test.test.sh` proving a failing file fails the whole run
   and is named in the output when run in parallel.
6. Record before and after wall-clock times in the task's outcome.

## Constraints

Do not drop, skip or reorder away any test, and do not change what the Go suite
or the whole-tree validation step runs. Do not change the `--budget` limits.
Do not weaken a test to make it parallel-safe. Do not run `bin/release`, tag,
push or publish.

## Success criteria

### C1: A failing shell test still fails the parallel run

Check: bin/test bin/test.test.sh

### C2: The whole suite passes with parallel shell tests

Check: bin/test

### C3: The budget run still works serially

Check: bin/test --budget bin/test.test.sh

### C4: Lint is clean

Check: bin/lint bin/test bin/test.test.sh

## Verification

Run `bin/test` and `bin/lint` from the repository root and report each exit
code. Run `bin/test` three times in a row to catch races and report that all
three passed. Report the measured serial and parallel shell-phase times and
state that they were taken on a possibly loaded machine.

## Claim

Owner: claude
Branch: task/TF-121
Worktree: /Users/jesper/src/taskfactory/.taskfactory/worktrees/TF-121
Base commit: a1dc807da91ff1ed5ed2b1537e4b3259e2c90dfa
Started at: 2026-11-28T17:49:26Z

## Outcome

Integrated through PR 4 on GitHub as a rebase merge (`1f6b2f3`), not through
`taskfactory integrate`, because the PR flow was used. `bin/test` runs the
shell test files with bounded parallel jobs: `BIN_TEST_JOBS`, default 4, and 1
means serial. `--budget` and `--verbose` stay serial. The worker measured the
shell phase at about 47 to 53s serial and about 25 to 28s with 4 jobs, on a
possibly loaded machine. Eight jobs showed no clear gain. A full `bin/test`
took 24.7s in the orchestrator's own run. `bin/test`, `bin/lint` and
`taskfactory verify TF-121` all passed.
