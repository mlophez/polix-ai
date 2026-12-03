---
name: synthesize
description: >
  Condenses a Markdown file or folder in place in caveman style, cutting filler and repetition, and proposes by the
  Pareto principle the information and process steps that do not change what its reader does: the user decides which
  of them go.
  It runs only when the user asks for it.
  It never adds information nor removes any the user did not approve.
user-invocable: true
disable-model-invocation: true
argument-hint: "[path of a Markdown file or folder, e.g. AGENTS.md, ai/plans/; empty asks for it]"
effort: high
model: opus
---

# Synthesizing Markdown

Reader usually an agent: text has value only when it changes what reader does.
Write everything in caveman style (see `Caveman style`): it is the point of this skill, not an option.

## Requirements

- [markdown.md](markdown.md) next to this file.
  Missing: stop, tell user.

## Input

- **Path**: a Markdown file, or a folder whose `.md` files are condensed one by one, from the arguments or the
  conversation.
  Missing: ask.

## Output

- **Files**: per file, path, lines and words before and after.
- **Cut**: per file, each piece of information and each process step removed with user approval, quoted short;
  pure wording cuts grouped, one line per kind with an example.
- **Kept**: proposed cuts the user rejected, or "none".
- **Deviations**: each place the original breaks [markdown.md](markdown.md), with line and fix, or "none".
- **Pending**: files skipped and checks failed or skipped, or "none".

## Limits

- Edit only files of `Input`; never stage nor commit.
- Never touch the floor (see `Floor`).
- Never remove an instruction, fact, condition, exception, decision, number, name, path, command, link nor process
  step without user approval (Step 5).
- Never add information, advice nor opinion; never change what a kept sentence means.
- Keep language and terminology of each file: never translate nor rename a term.
- Keep layout (list markers, numbering, kind of each block); condense text inside blocks.
- Unsure whether a sentence carries information: propose it as a cut, never drop it silently.

## How to operate

Copy this checklist and track your progress:

```text
Synthesize progress:
- [ ] Step 1: Read and back up each file (see Step 1).
- [ ] Step 2: For each file, draft the proposed cuts (see Step 2).
- [ ] Step 3: Ask the user which proposed cuts go (see Step 3).
- [ ] Step 4: Rewrite each file in caveman style (see Step 4).
- [ ] Step 5: Verify each file (see Step 5).
- [ ] Step 6: Report (see `Output`).
```

### Step 1: Read and back up each file

- Resolve path (see `Input`), list its Markdown files, read each whole.
- Copy each file to a temporary file made with `mktemp`, to compare in Step 5.
- Git does not track a file, or it has uncommitted changes: ask user before overwriting.

### Step 2: For each file, draft the proposed cuts

1. Find floor: search project with `rg` for links to its headings and tests or tools that read it; add to floor
   what they need (frontmatter keys, required sections, exact sentences a test matches).
2. File describes a process: write its outcome in one sentence, walk each step, branch, loop and check, asking what
   breaks in that outcome without it; draft changes by `Process`, in its order.
3. Rank each piece of information by `Value`; draft as cut every low-value piece; quote each short, give reason,
   number it.

### Step 3: Ask the user which proposed cuts go

- Show numbered proposals per file, grouped by `Process` and `Value`; ask which to apply (all, none, or numbers).
- Use `AskUserQuestion` when available; over four proposals: list them in text and ask for the numbers.
- List rejected proposals in `Kept`. No proposals: say so, go on.

### Step 4: Rewrite each file in caveman style

- Read [markdown.md](markdown.md) before first file.
- Over 300 lines: one section at a time, in order.
- Apply approved cuts and `Wording cuts`; rewrite every kept sentence in `Caveman style`; renumber kept steps and
  update the checklist.

### Step 5: Verify each file

1. Compare both versions: headings, links and inline code differ only by approved cuts; frontmatter, floor and fenced
   code blocks (but the checklist) identical:
   ```sh
   pattern='^#{1,6} .*|\]\([^)]*\)|`[^`]+`'
   diff <(rg -o "$pattern" "$original" | sort -u) <(rg -o "$pattern" "$file" | sort -u)
   ```
2. Find each piece of information not approved as cut in the new file; restore every missing one. Over 300 lines:
   launch a `general-purpose` subagent with both paths, the approved cuts and this prompt, then restore what it lists:
   ```text
   Compare the original Markdown file with its condensed version, reading both whole.
   List every instruction, fact, condition, exception, number, name, path, command or link the original holds and
   the condensed version lacks or states with another meaning, quoting the original line, unless it is among the
   approved cuts given.
   Answer "none" when nothing unapproved is lost; never list a cut of pure repetition or filler.
   ```
3. Reread new file whole against `Caveman style` and [markdown.md](markdown.md), and run `markdownlint` when project
   configures it; fix what you wrote, list in `Deviations` what the original already had.
4. Run tests or tools of Step 2 that read the file.

## References

### Caveman style

- Short imperative fragments, one idea each: "Missing: stop, tell user.".
- Drop articles, auxiliaries, filler connectors and "of" chains; keep connectors that carry logic: "unless", "only
  when", "because", "then".
- Condition first, colon, action: "Dirty tree: ask user.".
- Keep names, ids, paths, commands, numbers, literals and inline code exact.
- No invented abbreviations nor symbols in place of words (`w/`, `->`, `&`).
- Keep normative level (`MUST`, `SHOULD` of RFC 2119); drop emphasis words (`IMPORTANT`, `CRITICAL`).

### Wording cuts

Applied without asking, because they lose no information:

- Preambles that announce content, and closing summaries.
- Repetition: keep the most precise statement, drop or point to it ("see `Section`").
- Filler and hedging: "it is important to note that", "basically", "simply", "in order to".
- Emphasis words and capitals that only add weight, keeping the instruction they mark.
- Wordy phrasing: passive voice, nominalisations, long clauses.
- Emojis and decoration that carry no meaning.

### Process

Propose in this order; next only for what earlier left:

1. **Eliminate**: a step agent does by default, that restates another, or whose output no later step reads; a branch
   or mode ending in the same actions as another; a loop, retry, confirmation or check repeating an earlier one; a
   subagent, file or format one step can do in place.
2. **Combine**: steps in a row on same input with no stop between them; a one-bullet step joins its neighbour.
3. **Rearrange**: cheap checks that can stop the process first; join passes over same input.
4. **Simplify**: robust step states outcome, drops the how (keep exact how only where a mistake is costly or result
   must be consistent); compound condition becomes explicit branches or one condition; rare branch becomes one line,
   or moves to a reference file next to it when body passes 500 lines; sub-steps one level deep.

Never propose dropping what the outcome needs: input, output, limits, checks that catch a real failure.

### Value

High value, keep:

- Instructions and constraints, with conditions and exceptions ("only when", "unless", "except").
- Decisions and outcome, numbers, names, paths, commands, identifiers, error messages.
- A reason only when, without it, the instruction would be misapplied.

Low value, propose as cut:

- Context, motivation, history reader never acts on.
- Explanations of what reader already knows; generic advice any agent follows by default.
- Global rules that belong in `AGENTS.md` or `CLAUDE.md`, and mentions of other skills.
- Content serving another responsibility than the file's.
- Marginal cases with no effect on what reader does; examples beyond the one that shows the most.

### Floor

- Frontmatter, byte for byte.
- Fenced code blocks, byte for byte, except the checklist of steps, which follows the steps kept.
- Headings of required sections: text, level, order; headings of steps follow the steps kept.
- Links with their target, and text another file or a test matches.
- Quotes, legal or normative text, verbatim.
- Sentences that ask for caveman style, with their reason, verbatim.
