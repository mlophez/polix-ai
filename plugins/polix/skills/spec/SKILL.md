---
name: spec
description: Writes an outcome-driven plan.
user-invocable: true
disable-model-invocation: false
argument-hint: "[what to plan, e.g. add retries to the webhook sender, and where to save it; empty: the conversation]"
---

# Planning

Request in, plan file out. Plan plus code is all the builder gets.

## Requirements

- [spec.md](spec.md) next to this file. Missing: stop, tell user.

## Input

- **Request**: arguments or conversation. None: ask.
  Task file: plan from it, put it in `reference`. After: set only its `status: planned` and `plan: <path>`.
- **Plan**: existing path: adjust it (see `Adjusting a plan`). In `review` or `done`: stop, tell user.
  New path: write there. No path: see `Plan file`.

## Output

- **Plan**: path and `status`.
- **Decisions**: the `delegated` ones, or "none".
- **Pending**: blockers, missing docs or rules, deferred decisions, or "none".

## Limits

- No plan mode. No branch, commit or push.
- Write only the plan and the task's frontmatter.
- Tasks, not code. No snippets, no signatures.
- One plan, one whole change. No phases.
- Rules by id only. No agent, skill or tool names in the plan.

## How to operate

```text
Plan progress:
- [ ] Step 1: Read the project context and the code the change touches (see `Project context`).
- [ ] Step 2: Ask the user each decision the sources leave open (see Step 2).
- [ ] Step 3: Write the plan file, and ask for approval (see Step 3).
```

### Step 2: Ask the user each decision the sources leave open

- Code, git or docs answer it: don't ask. Code beats docs.
- Never choose alone, even small things.
- One decision per message. Options, recommended first.
- Ask the how only if it changes what users see, cost, risk, or is hard to undo.
- User leaves it to you: recommended, `source: delegated`.
- Deferred: to `Pending`. Plan not approved.

### Step 3: Write the plan file, and ask for approval

- Fill [spec.md](spec.md). No `<...>` left. No template comments left.
- Ask approval. Yes: `status: approved`. Comments: fix in place, ask again.

## References

### Project context

- Read `AGENTS.md` and all `yaml` rules.
- Rule applies: `description` trigger holds and `scope` matches. No `scope`: everywhere.
- Task never breaks a rule. Two rules clash: stop, report both ids.
- No docs or rules: copy the surrounding code, note it in `Pending`.

### Outcome

- Every requirement goes in `Outcome`. Never drop, weaken or add.
- What callers see: `Interface`. Rest: `Design`.
- `Interface`: every command, option, message, file, format, API, event changed. Names, fields, defaults, errors.
- `Journeys` (`CUJ-NN`): one per behaviour, boundary, error family.
  Story, then `Given`, `When`, `Then` as steps with real values: output, exit code, state.
  `But`: what must not change. Examples: [journeys.md](journeys.md).
- Exact data: literal `LIT-NN (exactly|contains):` plus fenced block, in first step that shows it. Elsewhere: id.
  Changing values: `<variable>`.
- Refactor: journeys `Kept: yes` for behaviour at risk.
- `Scope`: `In` what is touched, `Out` what is not and why.
- How-limit: `CON-NN`. Choice: `DEC-NN`, `On: outcome|approach`.

### Acceptance criteria

- `AC-NN`: `Requirement`, `Journeys`, `Verify`. Every journey in one criterion.
- `Requirement`: one EARS sentence. Stands alone. General rule, no journey values.
- Non-functional: own criterion, measurable threshold.
- Guarantee (security, platform): own criterion, one journey per way to break it.
- `Verify`: commands running only this criterion's tests, with expected result. Whole-project checks: `Verification`.

### Tasks

- `### T<N>: <title>`, in order. Each keeps all checks green.
- Slice by behaviour, not layer. Thinnest end-to-end first, then widen.
- Hard change: refactor first, own task.
- Contract and its callers: same task. External contract: expand-contract.
- `Expected files`: `Files` plus callers and tests. Over 20: split.
- Summary of 2-3 sentences, then spec.md fields.
- `Tests`: each `New` or `Kept`, with the `CUJ` or `AC` it checks.
- High risk (data, security, external contract, concurrency, delivery, untested behaviour):
  own task, named in `Risk`, plus a `Differential` comparing `HEAD`
  (`git archive HEAD | tar -x -C <temporary directory>`) with the working tree.
- Tests write only to temp dirs.

### Plan file

- Path: `<plans>/<name>.md`. Project naming, else short kebab-case English, no `.`. Unique. Never moved.
- English, except literals. One sentence per line, max 120 chars.
- Frontmatter: spec.md fields, in order. Empty: `none` or `[]`. `tasks` and `acceptance`: all `pending`.
- `risk.level`: high-risk task `high`, shared code `medium`, else `low`.
- Never invent `reference` or `artifacts`.
- `Overview`: executive summary. No paths, no jargon.
- Each fact once. Elsewhere: its id. Code by path and symbol, never line.
- No placeholders: "TBD", "handle edge cases", "similar to T1", undefined names.

### Adjusting a plan

- Edit in place. Ask only the touched decisions.
- Keep ids. New ones after the last.
- `done` task: never rewrite, add a new one.
- Changed criteria and tasks: `pending`. `status`: `planned` until approved again.
