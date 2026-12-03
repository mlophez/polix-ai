---
name: task
description: >
  Adds a task to the backlog in the folder of tasks, from a template with a frontmatter, ready for the skill spec.
  It asks only what the request leaves open, never plans the task nor writes code.
  It runs only when the user or the workflow of the project asks for it.
user-invocable: true
disable-model-invocation: false
argument-hint: "[the task to add, e.g. the export times out with 10,000 rows; empty to take it from the conversation]"
---

# Adding a task

Turn request into backlog task file: what is wrong or missing, outcome wanted, when done.
Tasks and plans folders: those project names in `AGENTS.md`, `CLAUDE.md` or session.
None named: `ai/tasks/` and `ai/plans/` below root.

## Requirements

- [template.md](template.md) next to this file.
  Missing: stop, tell user.

## Input

- **Request**: task to add, from arguments or conversation.
  Neither: ask user.
- **Task**: file of tasks folder to adjust, when request names or refers to one.
  Task written earlier in this session: task to adjust.

## Output

- **Task**: task file path, its `type`, `priority` and `status`.
- **Next step**: plan it with skill `spec` and task file path.
- **Pending**: `Open questions` task keeps, or "none".

## Limits

- Write only task file: never code, plan, docs nor another task.
- Never commit nor stage task file.
- Describe outcome, never implementation: no code blocks, snippets, signatures nor build steps.
- One task: one change a single plan can deliver; request holds several: propose one task each.
- Never invent requirement, cost, reference nor figure request or user did not give.

## How to operate

Copy this checklist and track your progress:

```text
Task progress:
- [ ] Step 1: Resolve request and task to adjust, if any (see `Input`).
- [ ] Step 2: Look for context in code, docs and backlog (see Step 2).
- [ ] Step 3: Ask in one round what template needs and request leaves open (see Step 3).
- [ ] Step 4: Write task file (see `Task file`).
- [ ] Step 5: Report (see `Output`), stop, return control to user.
```

### Step 2: Look for the context in the code, the docs and the backlog

1. Read `AGENTS.md` when not in context, for project layout and names.
2. List tasks folder and plans folder.
   Task already covers request: show it, ask whether to adjust it instead.
   Plan covers it: show it, offer to adjust it with skill `spec`.
3. Find with `rg` commands, files or symbols request names, to name them right in `Context`.
   Read only what names them; never study code in depth.

### Step 3: Ask in one round what the template needs and the request leaves open

- Ask only what changes task: `Problem` when its who or why is unclear, `Outcome`, `Done when`.
- `feature` or `idea`: ask role and benefit of each user story request does not settle.
- Ask `type` and `priority` when request does not settle them, each with recommended option first.
- Use `AskUserQuestion`, or grouped free text without it, in at most one round of four questions.
- Unanswered: goes to `Open questions`; never fill with own choice.
- Nothing open: skip step, say so.

## References

### Task file

Path: `<tasks>/<name>.md`, where `<tasks>` is tasks folder.
`<name>`: short kebab-case English from request.
Name taken by another task: choose different one.
Never rename nor move task once written.

Create from [template.md](template.md), sections in its order; replace every `<...>`.
Write in English; only literals keep their language: strings, messages, commands and data request quotes.
One sentence per line, never wrapped, no line over 120 characters, no tables.
Delete `Context` when empty; keep every other section, write "none" in empty one.

Frontmatter, beyond what placeholders say:

- `type`: `feature` new behaviour, `bug` wrong one, `refactor` change that keeps it.
  `chore` tooling, dependencies or build; `docs` docs only; `idea` one still to shape.
- `status`: `open` when written; skill `spec` sets `planned` with its `plan`.
  Set `done` or `dropped` only when user says so; build never touches task.
- `priority`: `high` blocks users or other work, `medium` usual, `low` can wait.
- `reference`: ticket, issue or link of request, or `none`; never invent one.
- `plan`: `none`; skill `spec` writes path of its plan.

Body:

- `User stories`: who wants what and for what: `As a <role>, I want <capability>, so that <benefit>.`
  - One line per role or capability task serves, for `feature` or `idea`; "none" for any other type.
  - Role: user, team or caller request names or user gives; never "a user" nor invented one.
  - Benefit: what role gains; cost and why now stay in `Problem`.
  - Capability: what role can do, in its words; `Outcome` names commands, files and messages.
  - Each story has at least one `Done when` item that shows capability.
- `Problem` holds why, `Outcome` what; neither says how.
- Each `Done when` item decidable by person or test, with expected result; never "works well".
- `idea` may leave `Done when` and `Scope` with "none"; carries doubts in `Open questions`.

### Adjusting a task

Revise file in place with targeted edits; never rewrite whole nor elsewhere.
Keep `created`, `plan` and `status`, unless user asks to change status.
