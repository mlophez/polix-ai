---
name: writing-agents
description: >
  Writes or rewrites a subagent of Claude Code in a fixed format plus what a clean context needs.
  It runs only when the user or the workflow of the project asks for it.
  It never writes a skill.
user-invocable: true
disable-model-invocation: false
paths: "**/agents/*.md"
argument-hint: "[the subagent to write or rewrite, e.g. .claude/agents/reviewer.md; empty for the conversation]"
---

# Writing a subagent

Subagent: one role run in clean context: its input, limits, steps and output, nothing else.

## Requirements

- [template.md](template.md) next to this file.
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

- Only write file of `Location`, and launcher as Step 6 says.
- Keep behaviour of current file: change what it does only when request asks.
- Never write placeholder `<...>` nor commented-out field into file.

## How to operate

Copy this checklist and track your progress:

```text
Subagent progress:
- [ ] Step 1: Resolve input (see `Input`); read current file and launcher if they exist.
- [ ] Step 2: Read conventions on subagents of `AGENTS.md`, `CLAUDE.md` and other subagents of location.
- [ ] Step 3: Write `description`; needs more than 3 sentences: propose splitting subagent.
- [ ] Step 4: Fill template.md (see `Frontmatter` and `Body`); delete parts that do not apply.
- [ ] Step 5: Sort each constraint into `Limits` or its step (see `Limits section`).
- [ ] Step 6: Align launcher: its prompt block matches `Input` and it relays every `Output` field.
- [ ] Step 7: Reread file against `Style` and `Design`, fix every line that breaks them; keep it under 500 lines.
- [ ] Step 8: For plugin, run `claude plugin validate plugins/<plugin>` and project tests.
```

## References

### Style

- Body prose in caveman style: drop articles and filler, short imperative clauses.
  Condition then colon then action ("Missing: stop, tell user.").
- Cut every word that adds no instruction.
- Each sentence on single line, never wrapped; over 120 characters: split it.
- English, imperative, second person, present tense: "Read plan", not "Subagent should read plan".
- One instruction per step or bullet.
  Give reason only when instruction would be misapplied without it, in one clause.
- Write only what model would not do by default: no explanations of git, Markdown, Jira or general good practice.
- Say each thing once; elsewhere point to its section ("see `Limits`").
- No preamble, no closing summary, no motivation paragraphs, no restating description in body.
- No emphasis words or capitals (`IMPORTANT`, `MUST`, `NEVER`, `CRITICAL`): every instruction has same weight.
  Bold only for field names.
- Examples only for exact format (command, message, prompt), one code block per format.
- Concrete over vague: paths, commands, tool names and field names, never "relevant files".
- No tables, no emojis.
- At most 500 lines.
- Follow conventions on subagents of project `AGENTS.md` or `CLAUDE.md` and of location tests.

### Design

- One subagent, one role: description joins unrelated jobs: split it.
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

- Required: title, opening paragraph, `Input`, `Output`, `Limits` and `How to operate`.
  `Requirements` and `References` only when they have content.
- `Input` fields match one to one lines of prompt block launcher sends (`Ticket:`, `Plan:`, `Notes:`).
  Block itself is written in launcher, not here.
- `Output` has fields launcher relays or acts on.
  Last one: `Pending`: what was not done, and questions or denials that stopped it.
- Subagent that reports fills `### Report template` of its own `References`.
- `Requirements` lists what must exist before first step (tools, MCP servers, files, branch, ticket).
  Also says what to do when each one is missing.
- `How to operate`: checklist in `text` code block model copies and ticks as it goes.
  One `<Task> progress:` line, then one `- [ ] Step N: <action>` line per step, in order.
  No nested items: step repeated per file or element says so in its own line.
- Step needing more than one line gets optional `### Step N: <action>` subsection after block.
  Its number and text match its checklist line.
- Reference content under one `## References` section, last of body.
  Each topic: `### <Topic>` subsection, only when a step points to it.
  None: omit `## References`.

### Limits section

Steps say what to do and in which order; `Limits` say what holds in every step.

- Keep in `Limits` only what holds across steps, of four kinds:
  - **Scope**: what it never touches ("Never edit the code yourself").
  - **Authority**: what it never decides ("Never commit").
  - **Trust**: whose word it never takes ("Count nothing as done on the builder's word").
  - **Evidence**: what every claim needs ("Give every finding the code at `file:line` or a command and its output").
- Keep limit only when it counters failure model shows without it: stopping early, trusting report, inventing findings,
  going out of scope.
- Constraint applying to one step: move into that step.
- Drop limit a mechanism already enforces: `tools`, blocking hook or failing check.
  `tools` without `Edit` nor `Write` enforces no read-only access while `Bash` stays: keep that limit.
- Word each limit as "Never ...", "Only ..." or what every element needs, one per bullet.
- Keep five to eight limits.
