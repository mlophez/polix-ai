---
name: build
description: Builds one task in this session, from a plan, a brief or the conversation, until it is correct.
user-invocable: true
disable-model-invocation: false
argument-hint: "[task, e.g. add-retries.md T2; empty to take the task from the conversation]"
---

# Building

Rules folder: the one project names; none named: `ai/rules/` below root.

## Requirements

- Task: a plan file, a brief user confirmed, or a change user described in conversation.
  None: stop, never invent task.

## Input

- **Task**: from arguments, else from conversation.
  Plan with no task named, or more than one candidate: ask user which one, never pick.
- Read task whole with what it depends on: outcome, scope, constraints, criteria, tests it names.

## Output

- **Task**: task built.
- **Changes**: files changed.
- **Tests**: tests run and result.
- **Criteria**: each task criterion with `met`, `not met` or `not verified`, and evidence.
- **Pending**: manual checks, failures not caused by change; or "none".

## Limits

- Ask only in `Input`: never after.
  Decide what task leaves open from code and rules; record it in `Pending`.
- Build only task: never another task nor anything out of its scope.
- Never edit plan nor brief.
- Never commit, push, stash, reset nor amend.
- Never run a command that installs, generates or formats unless task or `AGENTS.md` asks for it.

## How to operate

Copy this checklist and track your progress:

```text
Build progress:
- [ ] Step 1: Resolve task and read it whole (see `Input`).
- [ ] Step 2: Build it and run tests it names until they pass.
- [ ] Step 3: Check each task criterion (see `Criteria`); any `not met`: back to Step 2.
- [ ] Step 4: Report (see `Output`).
```

## References

### Criteria

- Check each criterion task names, or its outcome when it names none, against code and by running its `verify` when
  it has one.
- Give each verdict evidence: command and its output, or code at `file:line`.
- Needs manual check: leave `not verified`, record in `Pending`.
