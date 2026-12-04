---
name: build
description: Builds a whole plan, or one task of it, in this session, from a plan, a brief or the conversation, until it is correct.
user-invocable: true
disable-model-invocation: false
argument-hint: "[plan or task, e.g. add-retries.md or add-retries.md T2; empty to take it from the conversation]"
---

# Building

Rules folder: the one project names; none named: `ai/rules/` below root.

## Requirements

- Task: a plan file, a brief, or a change user described in conversation.
  None: stop, never invent task.

## Input

- **Tasks**: from arguments, else from conversation: the task named, or every task not `done` of plan, in plan order.
  More than one candidate plan or brief: ask user which one, never pick.
- Read each task whole with what it depends on: outcome, scope, constraints, criteria, tests it names.

## Output

- **Tasks**: each task built.
- **Changes**: files changed.
- **Tests**: tests run and result.
- **Criteria**: per task, each criterion with `met`, `not met` or `not verified`, and evidence.
- **Pending**: manual checks, failures not caused by change; or "none".

## Limits

- Ask only in `Input`: never after.
  Decide what a task leaves open from code and rules; record it in `Pending`.
- Build only tasks: never a task outside them nor anything out of their scope.
- Never edit plan nor brief.
- Never commit, push, stash, reset nor amend.
- Never run a command that installs, generates or formats unless task or `AGENTS.md` asks for it.

## How to operate

Copy this checklist and track your progress:

```text
Build progress:
- [ ] Step 1: Resolve tasks and read them whole (see `Input`).
- [ ] Step 2: Take next task, in order; none left: Step 5.
- [ ] Step 3: Build it and run tests it names until they pass.
- [ ] Step 4: Check its criteria (see `Criteria`); any `not met`: back to Step 3 for this task; none `not met`: Step 2.
- [ ] Step 5: Rerun tests and criteria of every task built; any `not met`: back to Step 3 for that task.
- [ ] Step 6: Report (see `Output`).
```

## References

### Criteria

- Check each criterion task names, or its outcome when it names none, against code and by running its `verify` when
  it has one.
- Give each verdict evidence: command and its output, or code at `file:line`.
- Needs manual check: leave `not verified`, record in `Pending`.
