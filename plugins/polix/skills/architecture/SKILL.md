---
name: architecture
description: >
  Measures architecture of repository, or part of it, in nine dimensions scored 1 to 5 on metrics and code.
  Critical: names weakness of each, challenges declared architecture, finds where an agent editing code will err
  and cases design does not model.
  Writes one report with prioritized recommendations and possible solutions; changes nothing else.
  Runs only when user asks for it.
user-invocable: true
disable-model-invocation: true
argument-hint: "[paths and dimensions, e.g. internal/app coupling agent-safety; empty for the whole repository]"
---

# Measuring the architecture

Compute metrics with commands, then judge and score each dimension of [rubric.md](rubric.md) on them and on code,
as critic, not advocate.
Reports and rules folders: those project names in `AGENTS.md`, `CLAUDE.md` or session.
None named: `ai/reports/` and `ai/rules/` below root.

## Requirements

- [rubric.md](rubric.md) and [template.md](template.md) next to this file.
  Missing: stop, tell user.
- `git` on `PATH`, working directory inside a git repository.
  Missing: list files with `rg --files`, skip `History metrics` of rubric.md, say so in `Pending`.

## Input

- **Scope**: paths from arguments.
  None: whole repository.
- **Dimensions**: dimensions of rubric.md arguments name, in any language.
  None: all nine.
  Agent traps and unmodeled cases: always reported, whatever dimensions named.

## Output

- **Report**: path of report file.
- **Scores**: each dimension measured with score, or `unscored`, and reason in one line.
- **Top**: three recommendations that matter most, each with solution recommended.
- **Traps**: agent traps and unmodeled cases found, and how many have `no mechanical guard`.
- **Pending**: what could not be measured and why, or "none".

## Limits

- Never edit a project file: report file is only file you write.
- Never run a command that changes working tree, index or history, nor one that installs a tool.
- Every score rests on metrics and findings at `file:line`.
- Score each dimension by levels of rubric.md, never by impression.
- Name main weakness of every dimension measured, even at 5, with its `file:line`; never a weakness without one.
- Never give overall score: each dimension stands alone.
- Mark each metric with command that produced it, or `approximate` when it comes from searching code.
- Report only architecture findings: bugs to audits, style to linters.
  Missing check inside one function: bug; case no module has a place to handle: unmodeled case.

## How to operate

Copy this checklist and track your progress:

```text
Architecture progress:
- [ ] Step 1: Resolve scope and dimensions (see `Input`), map modules (see Step 1).
- [ ] Step 2: Read declared architecture (see Step 2).
- [ ] Step 3: Compute graph metrics of whole repository and history metrics (see `Graph metrics` and
  `History metrics` in rubric.md).
- [ ] Step 4: Read code metrics point to (see Step 5).
- [ ] Step 5: Judge and score each dimension of input (see Step 6).
- [ ] Step 6: Find agent traps and unmodeled cases (see Step 7).
- [ ] Step 7: Write strengths and recommendations (see `Recommendations`).
- [ ] Step 8: Write report file from template.md (see `Report file`).
- [ ] Step 9: Relay `Output`, stop.
```

### Step 1: Map the modules

1. List files with `git ls-files`; leave out vendored, generated, lock, binary and test data files.
2. Module: unit declared architecture names; none: unit of language.
3. Count lines and files of each module with `wc -l`; note entry points: `main`, commands, handlers.

### Step 2: Read the declared architecture

Read `AGENTS.md`, `CLAUDE.md`, README, `docs/`, decision records, rules folder and architecture tests or linters
(dependency rules of `golangci-lint`, `import-linter`, `dependency-cruiser`, ArchUnit).
Note each layer, module and allowed dependency they declare, and whether a check enforces it.
None: `conformance` is `unscored` (see `Conformance` in rubric.md).

### Step 4: Read the code the metrics point to

1. Read whole modules with highest fan-in, highest fan-out, every cycle and top hotspots.
2. Every other module of scope: read its public surface and one entry point that uses it.
3. Scope too large to read this way: delegate sweep to at most two `Explore` subagents in one message, each with an
   area, metrics of its modules and questions of dimensions.
4. Subagent report is a lead: read yourself each file a finding cites before it reaches report.

### Step 5: Judge and score each dimension

1. Per dimension: gather its metrics, answer its questions of rubric.md with findings at `file:line`.
2. Give it level of rubric.md whose description it meets whole; between two levels: take lower, say why.
3. Name main weakness: what holds it below 5, or at 5, what would bring it down first.
4. In `conformance`, challenge declared architecture itself (see `Conformance` in rubric.md).
5. Scope smaller than repository: say in report scores hold only for that scope.

### Step 6: Find the agent traps and the unmodeled cases

1. Walk scope against each kind of `Agent traps` and each family of `Unmodeled cases` of rubric.md, starting from fix
   concentration, co-change pairs without import and conventions no check enforces.
2. Per trap: write change an agent would make, what breaks, why no check fails, and commit that confirms it when
   history has one.
3. Per unmodeled case: write case, module that should handle it, why none does today.
4. Give each first viable guard of `Guards` of rubric.md, or mark it `no mechanical guard`.
5. Rank: confirmed by history first, then `no mechanical guard`, then rest.
6. Leave out what has no concrete scenario: trap must name a change and a break, never abstract risk.

## References

### Recommendations

- One recommendation per root cause, with dimensions it improves, evidence at `file:line`, impact and effort (`low`,
  `medium` or `high`).
- Ground each on a finding of Step 5; never recommend a practice code gives no reason for.
- Trap or unmodeled case history confirms, or with `no mechanical guard`: also a recommendation, grouped with others
  of its root cause.
- Give each a priority:
  - **high**: root cause of score 1 or 2, a cycle, a dependency declared architecture forbids, or a trap history
    confirms with `no mechanical guard`.
  - **medium**: root cause holding a dimension at 3.
  - **low**: every other one.
- High one: two or three possible solutions that differ in idea, not detail.
  Each with idea, pros, cons, effort and risk.
  Name solution you recommend and why; sketch it as before and after in language of project.
- Any other one: single direction, one or two lines.
- Sort by priority, then number of dimensions improved, then effort, lowest first.
- Strengths: only what a recommendation could undo, with evidence, so none undoes it.

### Report file

Path: file in reports folder, `<reports>`.
Name it per project convention: `AGENTS.md`, `CLAUDE.md` or existing reports.
None: `<reports>/<date>-architecture-<name>.md`, `<date>` today as `YYYY-MM-DD`.
`<name>`: short kebab-case English from scope (`repository` for whole one).
File exists: add numeric suffix (`-2`), never overwrite.

- Fill `template.md`: its sections in order, every `<...>` replaced.
- Write in language of repository docs; none: English.
- One sentence per line, each line at most 120 characters, no tables.
