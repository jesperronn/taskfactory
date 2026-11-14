# TF-120: Release script does not require tag signing

## Goal

`bin/release --tag` refuses to create the tag unless `tag.gpgSign` is true in
the git config or `--allow-unsigned` is passed. The owner no longer wants
TaskFactory to care whether commits or tags are signed. Remove that gate so
the tag is created as the owner's own git configuration says, and nothing in
the release tooling checks or sets signing.

## Dependencies

None

## Scope

- In `bin/release`, remove the `tag.gpgSign` gate and the `--allow-unsigned`
  option. Keep the tag annotated. If a caller still passes
  `--allow-unsigned`, print a one-line note that the option is gone and
  continue, so old command lines do not break.
- Update `bin/release.test.sh`: drop the cases that expect a refusal without
  `tag.gpgSign`, and keep or add cases that show `--tag` creates an annotated
  tag with `tag.gpgSign` unset, false and true.
- Update `docs/release.md` (the Signing section and the `bin/release`
  description) and the usage text in `bin/release`.

## Constraints

Scripts still never pass `-s`, `-u` or any signing flag. Do not change the
dry-run gates other than signing, and never create a real tag, push or
publish. Do not touch the owner's git config.

## Success criteria

### C1: Tagging works without any signing config

Check: bin/release.test.sh

### C2: The gate and the option are gone from the script

Check: test "$(grep -c 'allow_unsigned=1' bin/release)" -eq 0

### C3: The release policy no longer requires signing

Check: test "$(grep -c 'refuses to create the tag unless' docs/release.md)" -eq 0

### C4: The full test suite passes

Check: bin/test

### C5: Lint passes

Check: bin/lint

## Verification

Run each check from the repository root and report each exit code.

## Claim

Owner: haiku-worker-120
Branch: task/TF-120
Worktree: /Users/jesper/src/taskfactory/.taskfactory/worktrees/TF-120
Base commit: 5e7aa3be3905d506e4cfc7dbbd1e2771d3fa2dca
Started at: 2026-11-14T12:00:54Z
