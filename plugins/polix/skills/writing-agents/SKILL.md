---
name: writing-agents
description: >
  Writes or rewrites a subagent of Claude Code in the format of writing-skills plus what a clean context needs.
  It runs only when the user or the workflow of the project asks for it.
  It never writes a skill: that is the skill writing-skills.
user-invocable: true
disable-model-invocation: false
paths: "**/agents/*.md"
argument-hint: "[the subagent to write or rewrite, e.g. .claude/agents/reviewer.md; empty for the conversation]"
---

# Writing a subagent

Subagent follows format of skill `writing-skills`, with differences below.

## Requirements

- [template.md](template.md) next to this file and skill `writing-skills` ([SKILL.md](../writing-skills/SKILL.md)).
  Missing: stop, tell user.
- For plugin subagent, `claude` on `PATH`.
  Missing: skip `claude plugin validate`, report it in `Pending`.

## Input

- **Task**: what subagent does, from arguments or conversation.
- **Launcher**: skill, subagent or session that launches it, and prompt it sends.
- **Location**: `.claude/agents/<name>.md` for project or `~/.claude/agents/<name>.md` for user.
  For plugin, `plugins/<plugin>/agents/<name>.md`.
  Request does not say: ask.
- **Current file**: subagent exists: rewrite it whole to this format, keeping its behaviour.

## Output

- **File**: path and line count.
- **Launcher**: file aligned and what changed in it, or "none".
- **Changes**: for rewrite, what was removed, merged or moved, one line each.
- **Pending**: checks, documentation or decisions left to user, or "none".

## Limits

- Apply `Limits` of skill `writing-skills`.
- Only change launcher to align its prompt block and what it relays (see Step 6).

## How to operate

Copy this checklist and track your progress:

```text
Subagent progress:
- [ ] Step 1: Read `Limits`, `Style`, `Body` and `Limits section` of skill `writing-skills`.
- [ ] Step 2: Resolve input (see `Input`); read current file and launcher if they exist.
- [ ] Step 3: Write `description`; needs more than 3 sentences: propose splitting subagent.
- [ ] Step 4: Fill template.md (see `Frontmatter` and `Body`); delete parts that do not apply.
- [ ] Step 5: Sort each constraint into `Limits` or its step (see `Limits section` of `writing-skills`).
- [ ] Step 6: Align launcher: its prompt block matches `Input` and it relays every `Output` field.
- [ ] Step 7: Reread file against `Style` and `Design`, fix every line that breaks them; keep it under 500 lines.
- [ ] Step 8: For plugin, run `claude plugin validate plugins/<plugin>` and project tests.
```

## References

### Design

- One subagent, one role: description joins unrelated jobs: split it.
- Body prose in caveman style, as `Style` of `writing-skills` says and agent `reviewer` shows.
- It does not see conversation: never refer to "the user said" or earlier context.
  Everything it needs comes in `Input`.
- It cannot ask user: decision missing: stop, return question and its options.
- Least privilege: `tools` lists only what it uses.
  Read-only subagent gets no `Edit` or `Write`; one that must not delegate gets `disallowedTools: Agent`.
- One file, cannot read files next to it: its templates go inside it, under `References`.

### Frontmatter

Write fields in order of [template.md](template.md).
Always write `name`, `description`, `model`, `effort` and `color`.
Omit others when not needed; never leave field commented out.

- `name`: kebab-case role noun (`builder`, `reviewer`), equal to file name.
- `description`: at most 3 sentences and 400 characters.
  Says what it does, who launches it, its main limit.
- `model`: `inherit` by default (launcher's model).
  `sonnet` or `opus` only when task needs specific model.
- `tools` or `disallowedTools`: only when restricting (see `Design`).
  `tools` with `Bash` but without `Edit` nor `Write` still writes files: add limit that it never changes them.
- `color`: one of `red`, `blue`, `green`, `yellow`, `purple`, `orange`, `pink` or `cyan`.
  Pick one no other subagent of same location uses: `rg -n '^color:' <folder of agents>`.
- `skills`: only when subagent runs a skill, as YAML list of skill names preloaded into its context.
  Body then says which skill steps it runs and which launcher does, without repeating skill.

### Body

Sections of [template.md](template.md), in its order:

- Required: every section except `Requirements` and `References`, which follow format of `writing-skills`.
- `Input` fields match one to one lines of prompt block launcher sends (`Ticket:`, `Plan:`, `Notes:`).
  Block itself is written in launcher, not here.
- `Output` has fields launcher relays or acts on.
  Last one: `Pending`: what was not done, and questions or denials that stopped it.
- Subagent that reports fills `### Report template` of its own `References`.
