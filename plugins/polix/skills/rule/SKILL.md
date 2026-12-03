---
name: rule
description: >
  Audits the rules of the folder of rules of the project and asks about each finding alone.
  Then it adds or removes the rules the user asks for.
  It runs only when the user or the workflow of the project asks for it.
  It never changes the code nor the configuration of the tools that enforce the rules.
user-invocable: true
disable-model-invocation: false
paths: "**/rules/*.yaml"
argument-hint: "[the rules to add or remove, or the document to migrate, e.g. docs/conventions.md; empty to only audit]"
---

# Auditing and writing rules

Audit every rule of rules folder, settle each finding with user, then add or remove rules.
Rules folder: the one project names in `AGENTS.md`, `CLAUDE.md` or session; default `ai/rules/`.
Rule has keys of `Rule format`; any other key kept for people and skills.

## Requirements

- YAML parser: first of `yq`, `python3` with `yaml` or `ruby -ryaml` that runs.
  None: skip parse of Step 7, report in `Pending`.
- Template [question.md](../grill-me/question.md) of skill `grill-me`, which stays invocable.
  Missing: stop, tell user.

## Input

- **Request**: rules to add or remove, or document to migrate them from, from arguments or conversation.
  None: audit only, then ask what to add or remove.

## Output

- **Audit**: findings by rule id and check, each with user answer; or "none".
- **Rules**: each rule added, removed, split or changed, with id and file.
- **Pending**: rules with `kind: unknown`, deterministic rules left without `check`, failed checks
  with output, and files not parsed.
  Also migrated rules a denied edit left in source, with their lines; or "none".

## Limits

- Write no rule before user answers its finding; audit only reads.
- Ask one finding per message with `grill-me` template; wait for answer.
- Never add rule that repeats or overlaps existing one: report existing id.
- Never write `scope`, `subject` or `check` user did not confirm.
- Set `check` only to file that already exists; deterministic rule without one: pending.
- Write only rules folder and migrated sources, `AGENTS.md` and `CLAUDE.md` included.
  In source, remove only rules user confirmed; edit denied, as for protected file: leave it.
- Never configure when rules are injected or checked: belongs to project tools.

## How to operate

Copy this checklist and track your progress:

```text
Rules progress:
- [ ] Step 1: Read every file of rules folder but `retired.yaml`, to know subjects, kinds and ids.
  Note whether `retired.yaml` exists: never read nor audited.
- [ ] Step 2: Audit every rule with nine checks (see `Audit`); list findings, write nothing.
  `retired.yaml` exists: its deletion is first finding and only one about it.
- [ ] Step 3: Ask about each finding alone (see `Question per finding`); apply each answer to rules.
- [ ] Step 4: Ask what to add or remove, from request or user.
- [ ] Step 5: Split additions into atomic rules, each with file, id, kind and subject (see `Rule format`).
- [ ] Step 6: Propose `scope` and `check` from code, say where each comes from, confirm once before writing.
- [ ] Step 7: Write rules, then parse each file and run each new `check`.
- [ ] Step 8: Remove each migrated rule from its source, only after its rule is written and parsed.
```

### Step 3: Ask and apply

Apply each finding's answer before next question, so later findings see current rules.
Rule split: main part keeps id and check, other parts take new ids, every description
naming the id follows.
Rule removed: delete it; id becomes free, no file keeps retired rules.
`retired.yaml` exists: its finding offers to delete it; other rules
audited as if absent; never complete fields of its rules.

### Step 5: New ids

New rule takes number after highest of its file, with file prefix.
Reuse gap only when user asks.
Missing file: create with `rules:` list ordered by id.

### Step 7: Check what is written

Parse each written file until it parses.
Run each new or changed `check` as `AGENTS.md` command that runs rule checks does, from root.
Failing check: `Pending` with output; code may not follow rule yet.

### Step 8: Remove the migrated rules

Remove from source each rule user confirmed as migrated, only that rule, once written and parsed.
Edit denied, as for protected file: leave rule there, list it with lines in `Pending`.
No document to migrate: skip step.

## References

### Rule format

```yaml
rules:
  - id: ARCH-3                       # prefix of the file and the next number after the highest
    kind: dependency                 # one of the kinds below
    subject: domain                  # free text: the part of the code it applies to
    description: >                   # one sentence: the trigger and what to do; a second one for the prohibition
      A domain imports only domains.
      Never import an adapter from a domain; take the value as a parameter.
    scope: ["internal/app/*/*.go"]   # non-empty globs of the files it applies to; the whole project is ["**"]
    deterministic: true              # true when a test decides it, false when only the review does
    check: tests/rules/arch-3.sh     # required when deterministic, forbidden when not; exit 0 when the code follows it
```

- Every field but `check` required; `check` exactly when `deterministic` is true.
- `kind` case sensitive, checked against list; `subject` never checked, only non-empty.
- Word each rule with trigger, exact names and alternative of every prohibition; no vague words.
- One file per topic: `architecture.yaml` (ARCH), `code-style.yaml` (STYLE), `testing.yaml` (TEST).
  Also `security.yaml` (SEC), `design.yaml` (DESIGN), or files project already has.
- Globs use `/`, relative to root: `*` stays in segment, `**` crosses segments, `*.md` matches anywhere.
- `check` names any file, relative to root: script, test, any file a command can run.
  No extension known to system: run as program; on Windows with `bash` or `python` by extension.

### Kinds

- `layout`: where files and folders live. Example: each use case has its own folder with its files.
- `dependency`: what may import what. Example: a domain imports only domains.
- `declaration`: what a file or type must declare or hold. Example: each use case declares its document.
- `naming`: how things are called. Example: the files of a use case are named after its verb.
- `purity`: what a part must never touch. Example: the logic does no input or output.
- `data`: shape and limits of data. Example: a rule has a non-empty scope.
- `flow`: order or way things run. Example: the shell loads, the logic decides, the output prints.
- `metric`: measurable limit. Example: a function has at most 50 lines.
- `testing`: how code is tested. Example: each rule of the architecture has one test.
- `docs`: what is documented and where. Example: a change of a command updates its document.
- `convention`: style code follows that no other kind names. Example: comments say why, never what.
- `unknown`: kind not decided or none fits; valid kind, always pending in audit.

### Audit

Run nine checks on every rule of files read, `retired.yaml` apart; keep one finding per problem, with ids
it involves:

1. **Fields**: all present and valid; report every `kind: unknown` as pending.
2. **Atomicity**: one subject, one kind; two of either: propose split.
3. **Duplicates and overlaps**: rules that say same, even in part, across files.
4. **Contradictions**: rules of same scope that cannot both hold.
5. **Wording**: trigger, exact names, alternative of each prohibition, no vague words.
   Permission that forbids nothing: finding.
6. **Deterministic or review**: `deterministic` matches what decides rule, test or review.
   Rule partly decided by test and partly left to review: split.
7. **Real scope**: globs match existing files and cover subject.
8. **Real check**: file exists and runs; failing one: pending with output.
9. **References**: ids its description names exist.

### Question per finding

Ask each finding with template [question.md](../grill-me/question.md), one message, two to four options.
Recommended option first; name rule ids and check; give fix of each option.
Number questions in order with total of findings.
Unanswered question: ask again; never apply default.
