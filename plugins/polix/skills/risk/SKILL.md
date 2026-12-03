---
name: risk
description: >
  Calibrates risk.weights and the thresholds changed_lines, changed_files and risk_score of polix.yaml.
  It measures past commits with polix risk --commit, so each gate catches the share of changes the team will review.
  It runs only when the user asks for it.
user-invocable: true
disable-model-invocation: true
argument-hint: "[share of commits to gate and commits to sample, e.g. 15% of the last 300; empty for 15% of 200]"
---

# Calibrating the risk

Measure past commits with `polix risk --commit`; tune `risk.weights` and measures of `polix.yaml`.

## Requirements

- `polix` on `PATH` and `polix.yaml` that `polix config check` accepts.
  Missing: stop, tell user to install polix or fix `polix.yaml`.
- History of at least 30 commits without merges in scope of a gate.
  Fewer: stop, tell user numbers would be noise.

## Input

- **Target**: share of commits each gate should hold on, from arguments; default 15%.
- **Sample**: how many non-merge commits of base branch to measure; default last 200.
- **Critical paths**: folders user knows are risky (security, money, state, migrations), when they say so.

## Output

- **Sample**: commits measured, branch, and commits of each gate scope.
- **Weights**: each glob added, changed or removed, with old and new weight and evidence; or "none".
- **Thresholds**: per gate, each measure with old and new number and share of sample it catches.
- **Caught**: share of sample each gate catches before and after.
- **Pending**: gates to add to `polix.yaml`, paths user should confirm as critical; or "none".

## Limits

- Change only `risk.weights` and numbers of `changed_lines`, `changed_files` and `risk_score` of existing entries.
  New gate, condition or verb: never add it; list it in `Pending`.
- Never write `polix.yaml` before confirmation of Step 7.
- Never write temporary file inside working tree: use system temporary folder.

## How to operate

Copy this checklist and track your progress:

```text
Risk progress:
- [ ] Step 1: Run `polix config check`, read `risk.weights` and each entry that uses a measure, with its scope.
- [ ] Step 2: Resolve input (see `Input`) and base branch (first of `base_branch` of polix.yaml, else main).
- [ ] Step 3: Measure sample once per gate scope (see `Measuring the history`).
- [ ] Step 4: Rank paths by share of score and fix and revert commits; propose weights (see `Calibration`).
- [ ] Step 5: Recompute sample scores with proposed weights.
- [ ] Step 6: Per gate, compute p50, p75, p90 and p95 of each measure and pick thresholds that catch the target.
- [ ] Step 7: Show the current and proposed values with the share each catches, and confirm once before writing.
- [ ] Step 8: Write values; run `polix config check` and `polix config fmt` until both report no problem.
- [ ] Step 9: Measure sample again; report share each gate catches now.
```

### Step 6: Per gate, compute p50, p75, p90 and p95 of each measure and pick thresholds that catch the target

Follow `Calibration`.
Gate whose measures sit under `any` holds when one reaches its threshold: shares add up.
Lead with `risk_score`, which follows weights.
Set `changed_lines` and `changed_files` near p95, as net for large changes of low weight.
Count commits whole `any` would catch; adjust until within 5 points of target.

### Step 7: Show the current and proposed values with the share each catches, and confirm once before writing

Show weights added, changed and removed, with evidence of each.
Show per gate current and proposed thresholds and share of sample each catches.
List up to 10 commits proposal catches and current does not, and up to 10 other way round.
Give their subject and measures.

## References

### Calibration

- No entry uses a measure: calibrate `risk.weights` alone; give thresholds in `Pending`, for `workflow`.
- Measure each gate with own scope: one `--changed` per glob of `changed` that scopes its measures.
- Leave out of statistics commits whose scope did not change (`changed_files 0`).
- Recompute candidate weight score from measure rows.
  Score: sum over files of weight times log2(1 + added + deleted), rounded half away from zero.
- Weight 0 to generated, vendored and lock files; below 1 to tests and docs.
  Above 1 only to paths with evidence of risk: fix or revert commits that touch them, or critical paths.
- Keep weights between 0 and 5, at most 10 globs; specific glob before generic one it overrides.
- Round threshold to clean number (5, 10, 25, 50, 100, 150, 200, 300...).
- Mechanical commit (rename, whole-tree format, release): outlier.
  Lower weight of its files instead of raising threshold for it.

### Measuring the history

`polix risk --commit` prints commit, three totals and one row per file (added, deleted, weight, score, path).
It uses weights of current `polix.yaml`.
Measure sample into one file per gate, with `--changed` of its scope.
Create one temporary folder for them with `mktemp -d`; write path it prints in each later command.
Commands below take `main` as base branch: write the one of Step 2 instead.

```sh
for c in $(git log --no-merges --format=%h -n 200 main); do
  polix risk --commit "$c" --changed '*.go' --changed go.mod
done > "<the folder of mktemp -d>/risk-go.txt"
```

Windows without POSIX shell: same loop with `foreach` in PowerShell, in new folder of `$env:TEMP`.
Find evidence of risk by path with files of fix and revert commits of sample.
Filter sample itself, since `-n` with `--grep` counts matching commits; never use `\b`, which `-E` lacks:

```sh
git log --no-merges --format=%H -n 200 main \
  | git log --stdin --no-walk -i -E --grep '(^|[^[:alnum:]_])(fix|revert|hotfix)' --name-only --format= \
  | sort | uniq -c | sort -rn
```
