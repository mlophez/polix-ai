---
name: grill-me
description: Interviews the user one decision at a time about a change and saves the confirmed decisions as a brief.
user-invocable: true
disable-model-invocation: false
argument-hint: "[the change to grill, or the path of a brief to resume; empty for the conversation]"
---

# Grilling a change

Ask the user one decision at a time until nothing about the change is assumed, and save it as a brief.

## Input

- **Subject**: the change, from the arguments, else the conversation; without either, ask for it.
- **Brief**: the path of a saved brief. Resume it: its decisions stand; ask its `Pending` and what the user reopens.

## Output

- **Brief file**: `<folder of plans>/<slug>.brief.md`, filled from [brief.md](brief.md) in the language of the session.
  The folder of plans is the one `AGENTS.md`, `CLAUDE.md` or the session names, `ai/plans/` by default.

## Limits

- Write only the brief file: never the code, never a commit.
- Never ask a fact the files, git, the tools or the docs answer.
- Never settle a decision yourself; take the recommended option only when the user leaves it to you (`delegated`).
- Ask one decision per message with [question.md](question.md) and wait for the answer.
- Ask the how only when it changes what a user sees, the cost or the risk, or is hard to undo.
- Never propose a next step: end when the brief is confirmed.

## How to operate

```text
Grilling progress:
- [ ] Step 1: Explore the rules and the code the subject touches.
- [ ] Step 2: Draft the approaches, the cases and the pre-mortem.
- [ ] Step 3: Ask each open decision.
- [ ] Step 4: Confirm the brief and write it whole.
```

### Step 1: Explore

- Read the rules of the project and, with `rg`, the code the subject touches.
- The code wins over the docs; note the gap in `Facts`.

### Step 2: Draft

- **Approaches**: two to four when more than one is reasonable; discard with a reason those that break a rule.
- **Cases**: walk `Cases`; each one the sources do not settle is a decision.
- **Pre-mortem**: why the change fails a month later, each reason with its mitigation.
- **Size**: when the change does not fit one review, the split by function is the first decision.

### Step 3: Ask

- Order: the problem and the split, then the what, then the approach, then the rest of the how.
- Record each answer as a decision; a deferred one goes to `Pending`.
- An answer that changes a settled decision reopens those that hang off it.

### Step 4: Confirm and write

- Show the decisions and `Pending`, and ask to confirm them with [question.md](question.md).
- An adjustment reopens the decisions it touches: back to Step 3.
- Once confirmed, write the brief file whole, overwriting the one resumed.

## References

### Cases

- Inputs: empty, missing, duplicated, too large, malformed, at each boundary.
- Failures: each dependency, file, call or command that can fail or time out.
- State and compatibility: the data, configuration and versions already there.
- Interactions: the features and callers that share the code or the data.
- Operation and security: concurrent runs, retries, undo, who may trigger it and what it exposes.
