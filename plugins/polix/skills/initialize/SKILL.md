---
name: initialize
description: >
  Writes the general context of the project in AGENTS.md, imported by CLAUDE.md, and the README.md from its templates.
  It runs only when the user asks for it.
user-invocable: true
disable-model-invocation: true
---

# Initializing the project context

Write `AGENTS.md` from [context.md](context.md) with project facts, and `CLAUDE.md` with line `@AGENTS.md`.
Write `README.md` from [readme.md](readme.md) for human readers.

## Requirements

- Templates next to this file: [context.md](context.md) and [readme.md](readme.md).
  Missing: stop, tell user.

## Input

- **Project**: current `AGENTS.md` if present, `README.md`, folder tree and `Justfile`/`Makefile`.
  Also manifests (`package.json`, `pyproject.toml`, `go.mod`, `pom.xml`...) and test configurations.
  Also CI pipelines (`.github/workflows/`, `.gitlab-ci.yml`, `bitbucket-pipelines.yml`...).
  Also AI folder if present, with its `rules/`, `plans/`, `reports/` and `tasks/`.
  AI folder: one project names in `AGENTS.md`, `CLAUDE.md` or session; `ai/` below root by default.
  Also root files that configure agents, such as their hooks or workflow.

## Output

- **Files**: `AGENTS.md` with its line count, `CLAUDE.md` and `README.md`.
- **Pruned**: details cut from `AGENTS.md` at Step 4, or "none".
- **Pending**: sections of each file left as `TBD`, or "none".

## Limits

- Write facts describing project as it is; never rules on how to write its code.
- Never write inferred value user did not confirm.
- Only write `AGENTS.md`, `CLAUDE.md` and `README.md`.

## How to operate

Copy this checklist and track your progress:

```text
Init progress:
- [ ] Step 1: Explore the project and propose the content of each section (see Step 1).
- [ ] Step 2: Interview the user (see Step 2).
- [ ] Step 3: Write `AGENTS.md`, `CLAUDE.md` and `README.md` (see Step 3).
- [ ] Step 4: Prune the details of `AGENTS.md` (see Step 4).
```

### Step 1: Explore the project and propose the content of each section

Read project read-only (see `Input`).
Propose content of each section of [context.md](context.md) and [readme.md](readme.md).
State origin of each proposal (e.g. "inferred from pyproject.toml").

### Step 2: Interview the user

- Show proposals; ask what project does not answer, never one question at a time.
  `AskUserQuestion` for closed questions, at most 4 per call; grouped free text for open ones.
- List sections of current `AGENTS.md` that [context.md](context.md) lacks; ask which to keep.
- Confirm once before writing, listing existing files to be overwritten.

### Step 3: Write `AGENTS.md`, `CLAUDE.md` and `README.md`

- Follow [context.md](context.md) and [readme.md](readme.md): keep their headings and fixed text.
- Replace each `<...>` with what it describes.
- Replace each `<!-- ... -->` guidance comment with its content, following conditions it states.
- Write no comment in `AGENTS.md` nor `README.md`: guidance comments are for this skill only.
- Keep verbatim, after last section, sections of current `AGENTS.md` user kept at Step 2.
  Tool may have added one, such as how to install it; only sections outside [context.md](context.md).
- Write in English; cut every word that adds no fact.
- Write each list item of `AGENTS.md` and `README.md` as short summary on one line of at most 120 characters.
  Never wrap; detail belongs in `docs/`.
- Fill `README.md` from `AGENTS.md` facts, with valid content of current `README.md` as proposal.
  Ask only what they do not cover: requirements, setup steps, usage examples.
- Section without content: `TBD`; section not applying to project: `Not applicable.`

### Step 4: Prune the details of `AGENTS.md`

- Reread `AGENTS.md` item by item, kept sections included; ask of each: would next feature make it stale?
- Cut what would: versions, libraries, files inside folder, lists that grow, counts, how command works inside.
- Keep exact commands, folders and their conventions; point to `docs/` for rest.
- Report items cut in `Output`.
