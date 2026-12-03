---
name: writing-skills
description: >
  Writes or rewrites a skill of Claude Code in a fixed format: frontmatter, fixed sections and a short, imperative body.
  It runs only when the user or the workflow of the project asks for it.
  It never writes a subagent: that is the skill writing-agents.
user-invocable: true
disable-model-invocation: false
paths: "**/skills/**"
argument-hint: "[the skill to write or rewrite, e.g. .claude/skills/commit/SKILL.md; empty for the conversation]"
---

# Writing a skill

Skill: way of doing one task: its input, limits, steps and output, nothing else.

## Requirements

- [template.md](template.md) next to this file.
  Missing: stop, tell user.
- For plugin skill, `claude` on `PATH`.
  Missing: skip `claude plugin validate`, report it in `Pending`.

## Input

- **Task**: what skill does and when it is used, from arguments or conversation.
- **Location**: `.claude/skills/<name>/SKILL.md` for project or `~/.claude/skills/<name>/SKILL.md` for user.
  For plugin, `plugins/<plugin>/skills/<name>/SKILL.md`.
  Request does not say: ask.
- **Current file**: skill exists: rewrite it whole to this format, keeping its behaviour.

## Output

- **File**: path and line count.
- **Changes**: for rewrite, what was removed, merged or moved, one line each.
- **Pending**: checks, documentation or decisions left to user, or "none".

## Limits

- Only write file of `Location` and its supporting files.
- Keep behaviour of current file: change what it does only when request asks.
- Never write placeholder `<...>` nor commented-out field into file.

## How to operate

Copy this checklist and track your progress:

```text
Skill progress:
- [ ] Step 1: Resolve input (see `Input`); read current file if it exists.
- [ ] Step 2: Read conventions on skills of `AGENTS.md`, `CLAUDE.md` and other skills of location.
- [ ] Step 3: Write `description`; needs more than 3 sentences: propose splitting skill.
- [ ] Step 4: Fill template.md (see `Frontmatter` and `Body`); delete parts that do not apply.
- [ ] Step 5: Sort each constraint into `Limits` or its step (see `Limits section`).
- [ ] Step 6: Reread file against `Style`, fix every line that breaks it, check it is under 500 lines.
- [ ] Step 7: For plugin, run `claude plugin validate plugins/<plugin>` and project tests.
```

## References

### Style

Style of every skill and subagent, also those `writing-agents` writes:

- Body prose in caveman style, as skill `build` and agent `reviewer`: drop articles and filler, short imperative
  clauses, condition then colon then action ("Missing: stop, tell user.").
- Cut every word that adds no instruction.
- Each sentence on single line, never wrapped; over 120 characters: split it.
- English, imperative, second person, present tense: "Read plan", not "Skill should read plan".
- One instruction per step or bullet.
  Give reason only when instruction would be misapplied without it, in one clause.
- Write only what model would not do by default: no explanations of git, Markdown, Jira or general good practice.
- Say each thing once; elsewhere point to its section ("see `Limits`"), supporting file, `docs/` document or skill.
- No preamble, no closing summary, no motivation paragraphs, no restating description in body.
- No emphasis words or capitals (`IMPORTANT`, `MUST`, `NEVER`, `CRITICAL`): every instruction has same weight.
  Bold only for field names.
- Examples only for exact format (command, message, subagent prompt), one code block per format.
- Concrete over vague: paths, commands, tool names and field names, never "relevant files".
- No tables, no emojis.
- At most 500 lines per file.
  Beyond: move reference material to supporting files (`<skill>/<topic>.md`).
  Step that needs it says when to read it.
- Follow conventions on skills of project `AGENTS.md` or `CLAUDE.md` and of location tests.

### Frontmatter

Write fields in order of [template.md](template.md).
Always write `name`, `description`, `user-invocable` and `disable-model-invocation`.
Omit others when not needed; never leave field commented out.
Never write `effort` nor `model`: they hold only for turn that invokes skill, so it runs on session's.

- `name`: kebab-case naming activity, equal to folder name.
  Gerund plus object (`writing-skills`, `creating-tickets`) or bare verb (`plan`, `commit`).
  Action noun (`review`, `pull-request`) also works; never vague noun (`helper`).
- `description`: at most 3 sentences and 400 characters, starting with third-person verb.
  Only part always in context: says what and when, never how.
  Needs more: skill does more than one task: split it.
- `user-invocable`: `true` unless only model may use skill.
- `disable-model-invocation`: `false` by default.
  `true` only for skill user alone launches and no other skill invokes.
  Rewriting: keep current value.
- `paths`: glob of files skill works on, only when model should see it only while on them.
- `argument-hint`: for every user-invocable skill that takes arguments, and only then.
  Hint shown after `/<name>`: arguments in brackets, example, and what empty argument means.
  Example: `"[page, section or code area, e.g. overview, components/billing; empty for all docs/]"`.
  Always quote it: YAML reads unquoted value starting with `[` as list.
- Skill invoking another skill lists it in `Requirements`, so that skill keeps `disable-model-invocation: false`.

### Body

Sections of [template.md](template.md), in its order:

- Required: title, opening paragraph, `Output` and `How to operate`.
  `Requirements`, `Input`, `Limits` and `References` only when they have content.
- `Requirements` lists what must exist before first step (tools, MCP servers, files, branch, ticket).
  Also says what to do when each one is missing.
  `Input` is what task receives, not what must exist.
- `Output` lists answer fields; last one says what is pending or blocked.
- Reference content under one `## References` section, last of body.
  Each topic: `### <Topic>` subsection (e.g. `### Jira ticket`), only when a step points to it.
  None: omit `## References`.
- `How to operate`: checklist in `text` code block model copies and ticks as it goes.
  One `<Task> progress:` line, then one `- [ ] Step N: <action>` line per step, in order.
  No nested items: step repeated per file or element says so in its own line.
- Step needing more than one line gets optional `### Step N: <action>` subsection after block.
  Its number and text match its checklist line.
- Phase of development flow ends its checklist with step "Stop and return control to the user".

### Limits section

Steps say what to do and in which order; `Limits` say what holds in every step.

- Keep in `Limits` only what holds across steps, of four kinds:
  - **Scope**: what it never touches ("Never edit the code yourself").
  - **Authority**: what it never decides ("Never commit", "Ask only before Step 4").
  - **Trust**: whose word it never takes ("Count nothing as done on the builder's word").
  - **Evidence**: what every claim needs ("Give every finding the code at `file:line` or a command and its output").
- Keep limit only when it counters failure model shows without it: stopping early, asking mid-run, trusting report,
  inventing findings, going out of scope.
- Constraint applying to one step: move into that step.
- Drop limit a mechanism already enforces: `tools`, blocking hook or failing check.
  `tools` without `Edit` nor `Write` enforces no read-only access while `Bash` stays: keep that limit.
- Word each limit as "Never ...", "Only ..." or what every element needs, one per bullet.
- Keep five to eight limits.
