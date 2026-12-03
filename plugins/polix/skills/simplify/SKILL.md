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
- **Process**: for each file, its `Signals` before and after, and every step, branch, mode, loop or check cut,
  merged, reordered or moved, with what the reader now does instead, or "none".
- **Cuts**: for each file, every piece of information removed, quoted short, with the reason it adds no value.
  Group the pure wording cuts in one line per kind with an example.
- **Pending**: the files skipped and the checks that failed, or "none".

## Limits

- Only edit the files of `Input`, and never stage nor commit them.
- Never touch the floor (see `Floor`).
- Never add information, advice nor opinion, nor change what a kept sentence means; rewording a kept instruction
  as an action (what, when, never) is allowed.
- Change the process only as `Process` allows, and never drop what its outcome needs: its input, its output,
  its limits and the checks that catch a real failure.
- Keep the language and terminology of each file, and its layout but for the steps.

## How to operate

Copy this checklist and track your progress:

```text
Simplify progress:
- [ ] Step 1: Resolve the path (see `Input`) and list its Markdown files.
- [ ] Step 2: Make sure each file can be restored (see Step 2).
- [ ] Step 3: For each file, find its reader and what fixes its text (see Step 3).
- [ ] Step 4: For each file that describes a process, simplify it first (see Step 4).
- [ ] Step 5: For each file, apply `Criteria`, rank each piece of information by `Value` and rewrite it keeping only
  the high value.
- [ ] Step 6: Verify the floor of each file (see Step 6).
- [ ] Step 7: Report (see `Output`).
```

### Step 2: Make sure each file can be restored

- When git does not track a file or it has uncommitted changes, ask the user before overwriting it.

### Step 3: For each file, find its reader and what fixes its text

- Name its reader: an agent (a skill, `AGENTS.md`, `CLAUDE.md`, a plan, a rule, a prompt) or a person (a README, docs).
- Search the project with `rg` for links to its headings and for tests or tools that read it.
- Add to its floor what they need: frontmatter keys, required sections, exact sentences a test matches.

### Step 4: For each file that describes a process, simplify it first

1. Write its outcome in one sentence: what exists or holds when the process ends.
2. Measure its `Signals`.
3. Walk each step, branch, mode, loop and check, and ask what breaks in that outcome without it.
4. Apply `Process` in its order, and renumber the steps.

### Step 6: Verify the floor of each file

1. Compare the frontmatter and the headings of the floor of both versions with `git diff`: they must be identical.
2. Compare the fenced code blocks, but the checklist, and the text of Step 3: they must be identical.
3. Run the tests or tools of Step 3 that read the file, and restore every piece of the floor that broke.

## References

### Criteria

- **Conciseness**: every instruction must change the agent's behavior; remove the explanations that do not.
- **No duplication**: global rules belong in the system context (`AGENTS.md`, `CLAUDE.md`), not in each skill;
  cut them, and cut the mentions of other skills: each skill stands alone.
- **Action-oriented**: say what to do, when to do it and what must never happen.
- **Minimal context**: keep only the information the current task requires.
- **Single responsibility**: the file does one thing; cut what serves another.
- **Caveman style**: short imperative fragments, one idea each; drop articles, connectors and "of" chains
  ("Missing: stop, tell user.", "Over 20: split."). Keep names, ids, paths and literals exact.

### Signals

- Steps, and sub-steps deeper than one level.
- Decision points: branches, modes and conditions ("when", "unless", "if").
- Loops, retries and confirmations.
- Constraints one step must meet at once; more than five or six is a signal.
- Compound conditions ("and/or", "either… or… unless").
- Lines of the body; more than 500 is a signal.

### Process

Apply in this order; go to the next only for what the earlier left:

1. **Eliminate**:
   - Cut a step the agent does by default, that only restates another, or whose output no later step reads.
   - Cut a branch or mode that ends in the same actions as another; state the difference inline.
   - Cut a loop, a retry, a confirmation or a check that repeats an earlier one, and a subagent, a file or a format
     one step can do in place.
2. **Combine**: merge steps that run in a row on the same input and never stop between them; a step with one bullet
   joins its neighbour.
3. **Rearrange**: put first the cheap checks that can stop the process, and join the passes over the same input.
4. **Simplify**:
   - A robust step, where several ways reach its outcome, states the outcome and drops the how; keep the exact how
     only in fragile steps, where a mistake is costly or the result must be consistent.
   - Rewrite a compound condition as explicit branches or one condition.
   - A branch for a case that seldom happens becomes one line (what to do, or stop and ask); when the body still
     passes 500 lines, move the rare branches to a reference file next to it and link it.
   - Keep sub-steps to one level; nest a step only when its parts run in order.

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
