---
name: build
description: >
  Implements a plan or a brief of grill-me in this session, then has reviewer and verifier check the whole change
  and asks the user once which findings to fix. It never commits nor pushes. It runs only when the user asks for it.
user-invocable: true
disable-model-invocation: true
argument-hint: "[plan, e.g. add-retries.md; empty to take the plan or the brief from the conversation]"
---

# Building

Implement the whole change yourself, in this session, then check it once at the end.
You build every task, launch `reviewer` and `verifier` together on the whole change, and triage their findings with
the user once: you fix what they pick, and nothing is reviewed again.
You never commit: the user asks for the commit.
For a plan built task by task by the subagent `builder`, with commits and passes, the skill is `build-with-agents`.
The folders of plans and rules are those the project names in `AGENTS.md`, `CLAUDE.md` or the session.
Without one, they are `ai/plans/` and `ai/rules/` below the root.

## Requirements

- A plan file of the folder of plans, as the skill `spec` writes it, or a brief the skill `grill-me` confirmed in the
  conversation.
  Without either, stop and offer the skill `spec` or the skill `grill-me`: never build without one nor write one.
- The subagents `reviewer` and `verifier`, as `<plugin>:reviewer` when a plugin provides them.
  Without them, as in Codex, follow `reviewer.md` and `verifier.md` in `../../agents/` yourself, and say in the report
  that the checks are not independent.

## Input

- **Source**: the plan from the arguments, else the plan or the brief of the conversation.
  With both or neither, ask the user which one; never pick one yourself.
- **Plan**: Markdown with a YAML frontmatter whose map `tasks` holds the ids `T1`, `T2`... and whose map `acceptance`
  holds `AC-01`, `AC-02`...; read its body as prose and find each item by its id.
  - `status: planned` is not approved: stop and ask the user to approve it with the skill `spec`.
  - `status: done`: tell the user and stop.
  - `status: review`: skip to the triage of Step 5.
  - Its `branch`, when the current branch is another: switch with `git switch <branch>`; never create it.
- **Brief**: the `Outcome`, `Contract`, `Journeys`, `Scope`, `Constraints` and `Criteria` of the brief.
  A brief is one task: it has no file, no status and no resume.

## Output

- **Source**: the plan with its `status`, or the brief.
- **Changes**: the files changed, by task and by fixed finding.
- **Acceptance**: with a plan, each AC with `met`, `not met`, `not verified` or `pending` and its evidence.
- **Findings**: the findings of reviewer and verifier, numbered, and which were fixed.
- **Pending**: the manual checks, the failures that are not the change's and the findings left open; or "none".
- **Next step**: the commit, which the user asks for.

## Limits

- Ask only in `Input` and in the triage of Step 5: never between them.
  Decide what the plan or the brief leaves open from the code and the rules, and record it in `Pending`.
- Never commit, push, stash, reset nor amend.
- Edit only the frontmatter of the plan, with targeted edits: its `status`, the status of each task in `tasks` and of
  each criterion in `acceptance`; never its body.
- Launch the subagents only at Step 4, in one message, and never again.
- Never run a command that installs, generates or formats unless the plan, the brief or `AGENTS.md` asks for it.
- Add the findings of the subagents as they are: none of your own, none dropped.
- Talk to the user in the language of the session.

## How to operate

Copy this checklist and track your progress:

```text
Build progress:
- [ ] Step 1: Resolve the source, its status and its branch (see `Input`); read the plan or the brief whole.
- [ ] Step 2: With a plan, set it `in-progress`.
- [ ] Step 3: Build each task in order, skipping those `done`, under the rules and the method of the project.
  Run the tests each task names; with a plan, set each task `done` once its tests pass, or `blocked` and stop.
- [ ] Step 4: Launch the checks in one message and wait for them (see `Checks`).
- [ ] Step 5: Triage the findings with the user once (see `Triage`).
- [ ] Step 6: Report (see `Output`).
```

## References

### Checks

- With a plan, launch `reviewer` and `verifier` in parallel:
  - `reviewer`, in change mode: `Change: the current change` and `Rules: <folder of rules>`.
  - `verifier`: `Plan: <path>`, `Task: final`, `Previous: none` and `Skipped: none`.
  Then set each criterion of `acceptance` as the verifier reports it, and the plan `review`.
- With a brief, launch only `reviewer`, in change mode, with the brief as the context of the change.

### Triage

- List the findings of both reports, numbered, grouped by root cause, `blocking` and `major` first.
- Ask the user once which to fix: all of them, the numbers they name, or none.
- Fix those, run the tests they touch, and never launch the subagents again.
- With a plan, set its `status` to `done` once the fixes pass.
