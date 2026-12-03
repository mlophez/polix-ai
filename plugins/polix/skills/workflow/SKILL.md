---
name: workflow
description: >
  Writes or changes polix.yaml, the workflow polix applies to the sessions of the agents on every event.
  It runs only when the user or the workflow of the project asks for it.
  It never writes the rules (the folder rules/ below path): that is the skill rule.
user-invocable: true
disable-model-invocation: false
paths: polix.yaml
argument-hint: "[what to enforce, e.g. no commit without tests; empty to review the current workflow]"
---

# Writing the workflow

Turn what user wants to enforce into `polix.yaml`, at repository root, in two layers (see `Format`).

## Requirements

- `polix` on `PATH`.
  Missing: stop, point to polix skill `doctor`.

## Input

- **Request**: what to enforce, from arguments or conversation.

## Output

- **Guardrails**: each item added to a `guardrails` shortcut, with its shortcut; or "none".
- **Entries**: each entry added to `on`, with event, verb and kind (gate, reminder or warning); or "none".
- **Diagram**: output of `polix graph` for events changed.
- **Try it**: how to see each new gate act in a branch, with `polix log`, before it reaches team.
- **Pending**: wishes left without entry and why; or "none".

## Limits

- Extend current `polix.yaml`; never rewrite unrelated entries.
- Write only `polix.yaml`; code rules go to rules folder with polix skill `rule`.
- Never remove option `polix config check` calls unknown before `polix update` rules out outdated polix.
- Never lower `requires`.

## How to operate

Copy this checklist and track your progress:

```text
Workflow progress:
- [ ] Step 1: Read `Format`, reference.yaml, polix.yaml, rules folder and Justfile, Makefile or package.json.
- [ ] Step 2: Ask until each wish maps to a `guardrails` shortcut, else to an event, its conditions and one verb.
- [ ] Step 3: Show items and entries to add; confirm once before writing.
- [ ] Step 4: Write them (see `Writing entries`); run `polix config check` until it reports no problem.
- [ ] Step 5: Run `polix graph`; show diagram of events changed.
```

## References

### Format

[reference.yaml](reference.yaml): annotated example of every `polix.yaml` option.

- First layer: `guardrails` shortcuts, basics every project wants, each a short list in its one form.
- Order is the one `polix config fmt` writes: `builtin`, then protections, then lifecycle shortcuts.
- `builtin` first: map of four switches, each `true` when left out, for what polix applies by itself.
  `forbid_commit_no_verify` refuses `git commit --no-verify` or `-n` in every repository.
  `forbid_git_destructive_commands` refuses forced `git push`, `git reset --hard` and forced `git clean`.
  Both blocks are presets: `forbidden_commands` items placed before written ones.
  `format_polix_files` formats `polix.yaml` and rules after each edit.
  `check_polix_files` runs `polix config check` on every commit that stages `polix.yaml`.
- Protections say what no actor may do: `protected_files`, `protected_branches` and `forbidden_commands`.
- Lifecycle shortcuts each run a command at one moment of work, in order work reaches them.
  Verb says what command does: `exec_` prepares, `format_` changes files, `check_` gates.
- `protected_branches`: list of strings; `protected_files`: list whose items are each a path glob or a map (`path`, a glob or list of globs, and `reason`): reason follows
  path in denial; first matching item gives it.
- `forbidden_commands` (`pattern`, `reason`): list of maps.
- `exec_on_start` (`run`, `message`): list of maps; runs on every session start, failure only informs.
- `format_on_edit` (`run`, `path`, `message`): list of maps; runs on each edited file of its `path`.
- `format_on_save` (`run`, `changed`, `message`): list of maps; runs right before agent stages files.
  Failure blocks agent's `git add` or `git stage`.
- `check_on_stop` (`run`, `changed`, `message`, `wait_agents`): list of maps; must pass before turn ends.
  Item waits for subagents still running unless `wait_agents: false`.
  With `also_on_save: true` also runs on every commit, after `check_on_save` items.
  `run_on_stop` is old name: rename to `check_on_stop` wherever it appears.
- `check_on_save` (`run`, `changed`, `message`): list of maps; git runs it on every commit, person's included.
  Takes `githooks` vocabulary: its `changed` matches staged files; only `{branch}` and `vars` expand.
- Second layer: `on` entries, for what no shortcut covers.
  That is orchestration of subagents (builders, reviewers), ticket, plan and any other condition or verb.
- `protected_files` and `forbidden_commands` are engine protections: deny before every `on` entry.
  Hold for every actor, no exceptions, also on files git ignores.
- polix expands other shortcuts into `on` entries, and `check_on_save` into `githooks.pre_commit` entries.
  `polix graph` draws them with shortcut name, `githooks` ones in subgraph `githooks.<event>`.
- Entry says when it applies (`when`, `unless`) and what it does (`action`, with one verb).
  Verb: `block`, `run` or `inject`.
- `on` entries skip edits outside repository; edits of git-ignored files fire them like any other.
- Reviewer subagent, such as `polix:reviewer`, judges code.
  Workflow requires its end with `finished`.

### Writing entries

- Wish a shortcut covers: item of that shortcut, in its one form, never `on` entry.
  Path no agent writes: `protected_files`; command no agent runs: `forbidden_commands`.
  Branch nobody commits on: `protected_branches`.
  Command preparing environment on every session start: `exec_on_start`.
  Formatter or linter of each edited file: `format_on_edit`.
  Formatter that must run right before agent stages files: `format_on_save`.
  Check that must pass before turn ends: `check_on_stop`.
  Check that must pass on every commit, whoever makes it: `check_on_save`.
  Tell user `check_on_save` also gates commits people make.
- Never write format of `polix.yaml` and rules, their check on commit, ban of `--no-verify`
  nor destructive git commands: `guardrails.builtin` applies them by default.
  Remove `format_on_edit`, `check_on_save` and `forbidden_commands` items that only repeat them.
  Set `builtin` key to `false` only when user asks to turn that practice off.
- Check that must pass both before turn ends and on every commit: one `check_on_stop` item with
  `also_on_save: true`; never same item written twice or through YAML anchors.
- Write `on` entry only for what no shortcut says: another event, condition or verb, exception, subagent.
- `protected_branches` or lifecycle shortcut falls short: write entries it stands for in `on`.
  `check_on_save` ones go in `githooks.pre_commit`.
  Take them from [reference.yaml](reference.yaml), remove shortcut items, tune entries.
- Protected path or forbidden command needs exception (actor, branch): write `block` in `on`.
  Give it `unless` instead of `guardrails` item, which has no exceptions.
- Gate that must hold: plain `block`, blocks every attempt until its `unless` holds.
- Add `once: true` to `block` only for reminder agent may rightly decline.
  Example: checking whether docs need update.
- Warning: `inject`, never `block`.
- Require check with polix `run`; never with condition on command AI ran, which never counts.
- Require subagent with `unless: { finished: <type> }`.
  Name in `changed` of `when` every file it looks at.
- Plugin agent: name with prefix in `actor` and `finished` (`polix:reviewer`, never `reviewer`).
  Agent of `.claude/agents/`: bare name.
- Exception: `not` in `when`, or condition in `unless`; never `contains` inside `any`.
- Order event entries by priority: first entry that blocks ends evaluation.
- Add `always: true` only to `run` whose result depends on more than files.
  Also to `inject` that must reach AI on every event.
- Put entry reason in YAML comment above it.
- Write `block`, `run` and `inject` messages in team language, as instructions agent can follow.
- `polix config check` names old name with new spelling: rewrite as told.
  Old names include `protected`, `base`, `max_stop_blocks`, `max_stop_retries`, `if`, `deny` and `record`.
  Also `done` and `turn_stop`.
- Change uses key, event, condition or verb file did not use yet: set `requires`.
  Set to output of `polix version`, unless it is `dev` or `requires` already newer.
- `path` changes: tell user to move folders `rules/`, `plans/`, `reports/` and `tasks/` of old one.
