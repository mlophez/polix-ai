---
name: audit
description: >
  Audits repository, or part of it, for bugs, flaws and inconsistencies with auditor subagents in parallel.
  Merges their reports into one ranked by severity, saves it in reports folder, fixes nothing.
  Runs only when user asks for it.
user-invocable: true
disable-model-invocation: true
argument-hint: "[paths and an optional focus, e.g. internal/app/setup security; empty for the whole repository]"
---

# Auditing

Reports and rules folders: those project names in `AGENTS.md`, `CLAUDE.md` or session.
None named: `ai/reports/` and `ai/rules/` below root.

## Requirements

- Subagent `auditor`, as `<plugin>:auditor` when a plugin provides it.
  Missing, as in Codex: read `../../agents/auditor.md` next to this skill, follow it yourself for each area.
- Report template, `template.md` next to this skill.
  Missing: stop, tell user.

## Input

- **Scope**: paths or areas from arguments.
  None: whole repository.
- **Focus**: kinds of finding from arguments: bug, security, robustness, inconsistency, dead or stale, tests.
  None: all.

## Output

- **Report**: path of report file.
- **Summary**: scope, areas and their auditors, findings per severity, three that matter most.
- **Findings**: each as severity, category, confidence, `file:line`, what is wrong, evidence, impact and fix direction.
- **Checks**: checks run and their result.
- **Coverage**: what was read whole, what only skimmed or skipped.
- **Pending**: what could not be audited and why, and question of which findings to fix.

## Limits

- Never edit a project file: report file is only file you write.
- Add no findings of your own; drop only duplicates.

## How to operate

Copy this checklist and track your progress:

```text
Audit progress:
- [ ] Step 1: Resolve scope and focus (see `Input`).
- [ ] Step 2: Split scope into areas (see `Areas`), show them to user, one line each.
- [ ] Step 3: Launch one `auditor` per area in a single message (see `Prompt`), wait for every report.
- [ ] Step 4: Relaunch once each auditor that failed or returned no report; fails again: report it in `Pending`.
- [ ] Step 5: Merge reports (see `Merge`).
- [ ] Step 6: Write merged report to its file from `template.md` (see `Report file`).
- [ ] Step 7: Relay merged report and path of its file (see `Output`).
- [ ] Step 8: Stop, return control to user.
```

## References

### Areas

- List files with `git ls-files`; leave out vendored, generated, lock and binary files.
- Split code by top-level units: packages, modules, services or apps.
- Group small units so every area has similar line count (`wc -l`).
- Add one area for docs: README, docs/, examples and config schemas, focus `inconsistency`.
- Scope under about 2000 lines or single unit: one auditor.
- At most 6 areas; each gets part of scope no other area has.

### Prompt

Send each auditor this block, in language of session:

```text
Scope: <the paths of its area>
Focus: <the focus, or "all">
Checks: <run for the first auditor, skip for the others>
Rules: <the path of the folder of rules, or "none" when it does not exist>
```

### Merge

- Merge findings with same root cause, keep every `file:line` and highest severity.
- Sort by severity, then confidence (`confirmed` before `likely`).
- Take checks from auditor that ran them.
- Join coverage and pending of every auditor.

### Report file

Path: file in reports folder, `<reports>`.
Name it per project convention: `AGENTS.md`, `CLAUDE.md` or existing reports.
None: `<reports>/<date>-audit-<name>.md`, `<date>` today as `YYYY-MM-DD`.
`<name>`: short kebab-case English from scope and focus (`repository` for whole one).
File exists: add numeric suffix (`-2`), never overwrite.

- Fill `template.md`: its sections in order, every `<...>` replaced.
- Write in language of repository docs; none: English.
- One sentence per line, each line at most 120 characters, no tables.
