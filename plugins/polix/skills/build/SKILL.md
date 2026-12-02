---
name: build
description: >
  Builds one task in this session, from a plan, a brief or the conversation, then has reviewer check the change and
  asks the user once which findings to fix. It never commits nor pushes. It runs only when the user or the workflow of the project asks for it.
user-invocable: true
disable-model-invocation: false
argument-hint: "[task, e.g. add-retries.md T2; empty to take the task from the conversation]"
---

# Building

Build one task yourself, in this session, and check it once at the end.
The folder of rules is the one the project names; without one, `ai/rules/` below the root.

## Requirements

- A task: one of a plan file, a brief the user confirmed, or a change the user described in the conversation.
  Without one, stop: never invent the task.
- The subagent `reviewer`, as `<plugin>:reviewer` when a plugin provides it.
  Without it, follow `reviewer.md` in `../../agents/` yourself, and say in the report that the check is
  not independent.

## Input

- **Task**: the task from the arguments, else from the conversation.
  With a plan and no task named, or with more than one candidate, ask the user which one; never pick one yourself.
- Read the task whole, with what it depends on: its outcome, scope, constraints, criteria and the tests it names.

## Output

- **Task**: the task built.
- **Changes**: the files changed, for the task and for each fixed finding.
- **Tests**: the tests run and their result.
- **Criteria**: each criterion of the task with `met`, `not met` or `not verified` and its evidence.
- **Findings**: the findings of reviewer, numbered, and which were fixed.
- **Pending**: the manual checks, the failures that are not the change's and the findings left open; or "none".
- **Next step**: the commit, which the user asks for.

## Limits

- Ask only in `Input` and in the triage of Step 5: never between them.
  Decide what the task leaves open from the code and the rules, and record it in `Pending`.
- Build only the task: never another task nor what is out of its scope.
- Never edit the plan or the brief.
- Never commit, push, stash, reset nor amend.
- Launch the subagent only at Step 4, and never again.
- Never run a command that installs, generates or formats unless the task or `AGENTS.md` asks for it.
- Add the findings of the subagent as they are: none of your own, none dropped.

## How to operate

Copy this checklist and track your progress:

```text
Build progress:
- [ ] Step 1: Resolve the task and read it whole (see `Input`).
- [ ] Step 2: Build it and run the tests it names, until they pass.
- [ ] Step 3: Check each criterion of the task (see `Criteria`).
- [ ] Step 4: Launch `reviewer` in change mode and wait for it (see `Check`).
- [ ] Step 5: Triage the findings with the user once (see `Triage`).
- [ ] Step 6: Report (see `Output`).
```

## References

### Criteria

- Check each criterion the task names, or its outcome when it names none, against the code and by running its
  `verify` when it has one.
- Give each verdict its evidence: the command and its output, or the code at `file:line`.
- Fix a criterion `not met` before Step 4; leave `not verified` the ones that need a manual check, in `Pending`.

### Check

- Launch `reviewer` in change mode: `Change: the current change`, `Rules: <folder of rules>` and the task as the
  context of the change.

### Triage

- List the findings, numbered, grouped by root cause, `blocking` and `major` first.
- Ask the user once which to fix: all of them, the numbers they name, or none.
- Fix those, run the tests they touch, and never launch the subagent again.
