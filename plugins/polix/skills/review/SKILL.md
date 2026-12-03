---
name: review
description: >
  Reviews a change without a plan (files, a range or the current change) with subagent reviewer in change mode.
  Relays verdict on code quality: design, rules, bugs and tests; saves report, fixes nothing.
  Runs only when user asks for it.
user-invocable: true
disable-model-invocation: true
argument-hint: "[range or files, e.g. HEAD~3..HEAD or internal/app/setup; empty for the current change]"
---

# Reviewing

Reports and rules folders: those project names in `AGENTS.md`, `CLAUDE.md` or session.
None named: `ai/reports/` and `ai/rules/` below root.

## Requirements

- Subagent `reviewer`, as `<plugin>:reviewer` when a plugin provides it.
  Missing, as in Codex: read `../../agents/reviewer.md` next to this skill, follow it yourself in this session.
- Report template, `template.md` next to this skill.
  Missing: stop, tell user.

## Input

- **Change**: range or files from arguments.
  None: current change: branch against its base plus staged, unstaged and untracked.

## Output

- **Report**: path of report file.
- **Verdict**: subagent verdict and change it reviewed.
- **Findings**: findings by severity, with `file:line`, what is wrong and fix direction.
- **Triage**: subagent triage table, one row per finding: fix by `auto` or `human`, pros and cons.
- **Pending**: what subagent could not review, and question of which findings to fix.

## Limits

- Never edit a project file: report file is only file you write.
- Relay subagent findings as they are: add none of your own, drop none.

## How to operate

Copy this checklist and track your progress:

```text
Review progress:
- [ ] Step 1: Resolve change (see `Input`); `git status` and diff show nothing: tell user, stop.
- [ ] Step 2: Launch `reviewer` with prompt (see `Prompt`), wait for its report.
- [ ] Step 3: Relay report (see `Output`).
- [ ] Step 4: Write report to its file from `template.md` (see `Report file`).
- [ ] Step 5: Stop, return control to user.
```

## References

### Prompt

Send subagent this block, in language of session:

```text
Change: <range or files, or "the current change">
Rules: <the path of the folder of rules, or "none" when it does not exist>
```

### Report file

Path: file in reports folder, `<reports>`.
Name it per project convention: `AGENTS.md`, `CLAUDE.md` or existing reports.
None: `<reports>/<date>-review-<name>.md`, `<date>` today as `YYYY-MM-DD`.
`<name>`: current branch in kebab-case.
On base branch: `<name>` is short kebab-case English from what change does.
File exists: add numeric suffix (`-2`), never overwrite.

- Fill `template.md`: its sections in order, every `<...>` replaced, from subagent report.
- Write in language of repository docs; none: English.
- One sentence per line, each line at most 120 characters, no tables.
