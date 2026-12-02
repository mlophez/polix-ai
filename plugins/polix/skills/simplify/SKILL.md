---
name: simplify
description: >
  Prunes a Markdown file or folder in place by the Pareto principle, cutting the information and wording that do not
  change what its reader does, and lists every cut.
  It runs only when the user asks for it.
  It loses information on purpose.
user-invocable: true
disable-model-invocation: true
argument-hint: "[path of a Markdown file or folder, e.g. AGENTS.md, ai/plans/; empty asks for it]"
---

# Simplifying Markdown by Pareto

Keep the 20% of each file that gives 80% of its value and cut the rest, even when it is true.
Its reader is usually an agent: a piece of text has value only when it changes what the reader does.

## Input

- **Path**: a Markdown file, or a folder whose `.md` files are pruned one by one, from the arguments or the conversation.
  Without it, ask for it.

## Output

- **Files**: for each file, its path and its lines and words before and after.
- **Cuts**: for each file, every piece of information removed, quoted short, with the reason it adds no value.
  Group the pure wording cuts in one line per kind with an example.
- **Pending**: the files skipped and the checks that failed, or "none".

## Limits

- Only edit the files of `Input`, and never stage nor commit them.
- Never touch the floor (see `Floor`).
- Never add information, advice nor opinion, nor change what a kept sentence means; rewording a kept instruction
  as an action (what, when, never) is allowed.
- Keep the language, terminology and layout of each file.

## How to operate

Copy this checklist and track your progress:

```text
Simplify progress:
- [ ] Step 1: Resolve the path (see `Input`) and list its Markdown files.
- [ ] Step 2: Make sure each file can be restored (see Step 2).
- [ ] Step 3: For each file, find its reader and what fixes its text (see Step 3).
- [ ] Step 4: For each file, apply `Criteria`, rank each piece of information by `Value` and rewrite it keeping only
  the high value: merge or cut sections and steps too.
- [ ] Step 5: Verify the floor of each file (see Step 5).
- [ ] Step 6: Report (see `Output`).
```

### Step 2: Make sure each file can be restored

- When git does not track a file or it has uncommitted changes, ask the user before overwriting it.

### Step 3: For each file, find its reader and what fixes its text

- Name its reader: an agent (a skill, `AGENTS.md`, `CLAUDE.md`, a plan, a rule, a prompt) or a person (a README, docs).
- Search the project with `rg` for links to its headings and for tests or tools that read it.
- Add to its floor what they need: frontmatter keys, required sections, exact sentences a test matches.

### Step 5: Verify the floor of each file

1. Compare the frontmatter and the headings of the floor of both versions with `git diff`: they must be identical.
2. Compare the fenced code blocks, but the checklist, and the text of Step 3: they must be identical.
3. Run the tests or tools of Step 3 that read the file, and restore every piece of the floor that broke.

## References

### Criteria

- **Pareto**: keep the 20% of the text that gives 80% of its value.
- **Conciseness**: every instruction must change the agent's behavior; remove the explanations that do not.
- **No duplication**: global rules belong in the system context (`AGENTS.md`, `CLAUDE.md`), not in each skill;
  cut them, and cut the mentions of other skills: each skill stands alone.
- **Action-oriented**: say what to do, when to do it and what must never happen.
- **Minimal context**: keep only the information the current task requires.
- **Single responsibility**: the file does one thing; cut what serves another.

### Value

High value, keep:

- Instructions and constraints, with their conditions and exceptions ("only when", "unless", "except").
- Decisions and their outcome, numbers, names, paths, commands, identifiers and error messages.
- A reason only when, without it, the instruction would be misapplied.

Low value, cut:

- Context, motivation and history the reader never acts on.
- Preambles, closing summaries and restatements of another section.
- Explanations of what the reader already knows, and generic advice or warnings any agent follows by default.
- Marginal cases with no effect on what the reader does, and examples beyond the one that shows the most.
- Filler, hedging, emphasis words, decoration and wordy phrasing.

### Floor

- The frontmatter, byte for byte.
- The fenced code blocks, byte for byte, except the checklist of steps, which follows the steps kept.
- The headings of the required sections, their text, level and order; the headings of the steps follow the steps kept.
- Links with their target, and the text another file or a test matches.
- Quotes, legal or normative text, verbatim.
