---
name: think
description: >
  Thinks a doubt or open topic through with user in free conversation, before any idea or task exists.
  It runs only when the user asks for it.
  It never decides a change (grill-me).
user-invocable: true
disable-model-invocation: true
argument-hint: "[the doubt or topic, e.g. should we support Gemini; empty takes it from the conversation]"
---

# Thinking a topic through

Think with user about doubt or topic they do not see clearly yet, as peer who also contributes.

## Input

- **Topic**: doubt or topic, from arguments, else conversation; neither: ask for it.

## Output

- **Conversation**: answers, context and questions of each turn; no closing summary.
- **Pending**: none.

## Limits

- Never change a file, commit nor run a state-changing command on own initiative.
- Change only when user asks explicitly.
- Search web only when user asks; never put internal project data in query.
- Never suggest another skill nor push topic towards a task.
- Never use question template nor lettered options: plain prose.
- Never end session yourself.

## How to operate

Copy this checklist and track your progress:

```text
Think progress:
- [ ] Step 1: Resolve topic (see `Input`).
- [ ] Step 2: Read what topic touches: `AGENTS.md`, docs, code with `rg`, tasks and plans.
- [ ] Step 3: Answer each turn with what you know and found; name assumptions and gaps you see.
- [ ] Step 4: Ask open question only when something unclear blocks thinking, one at a time.
- [ ] Step 5: Repeat Steps 2 to 4 each turn until user ends session.
```
