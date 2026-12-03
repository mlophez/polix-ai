---
name: grill-me
description: Interviews the user one decision at a time about a change and saves the confirmed decisions as a brief.
user-invocable: true
disable-model-invocation: false
argument-hint: "[the change to grill, or the path of a brief to resume; empty for the conversation]"
---

# Grilling a change

Ask user one decision at a time until nothing about change is assumed; save it as brief.

## Input

- **Subject**: change, from arguments, else conversation. Neither: ask.
- **Brief**: path of saved brief. Resume it: its decisions stand; ask its `Pending` and what user reopens.

## Output

- **Brief file**: `<folder of plans>/<slug>.brief.md`, filled from [brief.md](brief.md) in session language.
  Folder of plans: one `AGENTS.md`, `CLAUDE.md` or session names; `ai/plans/` by default.

## Limits

- Write only brief file: never code, never commit.
- Never ask a fact files, git, tools or docs answer.
- Never settle a decision yourself; take recommended option only when user leaves it to you (`delegated`).
- Ask one decision per message with [question.md](question.md).
- Ask the how only when it changes what user sees, cost or risk, or is hard to undo.
- Never propose next step: end when brief is confirmed.

## How to operate

```text
Grilling progress:
- [ ] Step 1: Explore the rules and the code the subject touches, and draft the approaches and the cases.
- [ ] Step 2: Ask each open decision.
- [ ] Step 3: Confirm the brief and write it whole.
```

### Step 1: Explore and draft

- **Rules and code**: read project rules and, with `rg`, code subject touches; code wins over docs: note gap in `Facts`.
- **Approaches**: two to four when more than one is reasonable; discard, with reason, those breaking a rule.
- **Cases**: walk `Cases`; each one sources do not settle is a decision.
- **Size**: change does not fit one review: split by function is first decision.

### Step 2: Ask

- Order: problem and split, then what, then approach, then rest of how.
- Record each answer as decision; deferred one goes to `Pending`.
- Answer changes settled decision: reopen those hanging off it.

### Step 3: Confirm and write

- Show decisions and `Pending`; ask to confirm with [question.md](question.md).
- Adjustment: reopen decisions it touches, back to Step 2.
- Confirmed: write brief file whole, overwriting one resumed.

## References

### Cases

- Inputs: empty, missing, duplicated, too large, malformed, at each boundary.
- Failures: each dependency, file, call or command that can fail or time out.
- State and compatibility: data, configuration and versions already there.
- Interactions: features and callers sharing code or data.
- Operation and security: concurrent runs, retries, undo, who may trigger it and what it exposes.
