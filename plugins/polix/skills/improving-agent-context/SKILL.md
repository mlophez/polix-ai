---
name: improving-agent-context
description: >
  Improves the context an agent receives in each phase of the flow, from the repository and from outside it: it
  detects duplicates, contradictions, inconsistencies and misplaced facts, and rewrites the sources the user confirms.
  It runs only when the user asks for it.
  It never condenses text no finding touches: that is the skill synthesize.
user-invocable: true
disable-model-invocation: true
argument-hint: "[file or folder to fix, optionally against places, e.g. ai/ctx against AGENTS.md; empty for all]"
---

# Improving the context of an agent

Map what agent receives in each phase of flow; cross it, within phase and across phases.
Rewrite repository so each fact is stated once, in its home, same way in every phase, as user confirms.

## Requirements

- Git repository: Step 1 lists its sources with `git ls-files`.
  Missing: stop, tell user.

## Input

- **Target**: path of repository file or folder to fix, from arguments or conversation.
  Missing: target is every repository source (see `Sources`).
- **Against**: places to cross target with, paths after `against` in arguments or conversation.
  Missing: places are every source of phases target reaches (see `Phases`).

## Output

- **Phases**: each phase, with sources it receives, one line each.
- **Conflicts**: each pair of sources of one phase that contradict each other, or "none".
  Give both lines quoted, wording written and mark `external` when it applies (see Step 5).
- **Inconsistencies**: each fact one phase states otherwise than another, or "none".
  Give both lines, both phases, wording written and mark `external` when it applies.
- **Duplicates**: each fact cut, merged or replaced with pointer, or "none".
  Give file and line it left, source that keeps it and marks `on demand` and `external` when they apply.
- **Misplaced**: each fact outside source of its kind, or "none".
  Give its line, its home (see `Homes`) and whether it moved.
- **Kept**: each finding left as it was, with reason, or "none".
- **Files**: each file edited, with lines before and after.
- **Pending**: edits a hook denied, with their diff, and checks failed or skipped, or "none".

## Limits

- Only edit target files and home a merge or move writes to; never stage nor commit them.
- Never edit source outside repository, nor cut copy because one holds it: it belongs to one user.
- Edit no file until user confirms diff of Step 8.
- Cut `on demand` duplicate, or replace it with pointer, only when user confirms it with its mark in sight.
- Rewrite only sentences a finding touches: rest of each file keeps its words.
- Never add fact no source states, nor pick side of contradiction without evidence: leave it to user.
- Give every finding both sources with their lines, or session context quoted.
- Unsure whether two sources say same: keep both, list pair in `Kept`.

## How to operate

Copy this checklist and track your progress:

```text
Improve progress:
- [ ] Step 1: List the sources of the repository and from outside it (see `Sources`).
- [ ] Step 2: Map the phases and the sources each one receives (see `Phases`).
- [ ] Step 3: Read the sources of the target, of the phases it reaches and of `Against` (see Step 3).
- [ ] Step 4: Cross the facts within each phase and across phases (see Step 4).
- [ ] Step 5: Classify each finding and decide its fix (see Step 5).
- [ ] Step 6: Search with `rg` for links to the headings of each file to edit and for tests or tools that read it.
- [ ] Step 7: Apply the fixes to copies of the files in a temporary folder and verify them (see Step 7).
- [ ] Step 8: Show the findings and the diff, and wait for the confirmation (see Step 8).
- [ ] Step 9: Write the confirmed files over the originals, run the checks and report (see Step 9).
```

### Step 3: Read the sources of the target, of the phases it reaches and of `Against`

- Read every target source whole.
- At most three phases target reaches, or no subagents (as in Codex): read every other source whole too.
- More: leave other sources to subagents of Step 4.

### Step 4: Cross the facts within each phase and across phases

1. More than three phases target reaches and subagents available: split phases in at most eight groups.
2. Delegate each group to `general-purpose` subagent, all in one message.
   Give each its phases, paths of sources of each and session context it receives, quoted.
   Pass it this prompt:
   ```text
   Each phase given is one moment of the flow of an agent, with the sources it receives together.
   Read every source given whole.
   For each phase, list every fact two of its sources state, by meaning and not by wording, with both files and lines.
   Classify each one as identical, partial (quote what one adds) or contradicting.
   Answer "none" for a phase where no two sources share a fact.
   For each source, also list every format, name, path, command, number and condition it states, with its line.
   ```
3. Check each pair and fact subagent reports against lines it quotes; drop those they do not support.
4. List each instruction, fact, condition, exception, number, name, path, command and link of each source you read.
5. Cross them with each other and with facts subagents listed, to find pairs across phases.
6. Find sources stating each one by meaning; use `rg` only to locate its names, paths and commands.

### Step 5: Classify each finding and decide its fix

1. Classify each pair and decide its fix:
   - **Identical**: two sources of one phase state it, copy says nothing other lacks: cut copy.
   - **Partial**: copy adds condition, exception or detail.
     Merge it into sentence that keeps fact, cut copy.
   - **Conflict**: two sources of one phase state it differently.
     Rewrite losing side to winning one, then treat pair as identical.
   - **Inconsistency**: two phases state it differently, as format one skill writes and another reads.
     Rewrite losing side to winning one.
   - **Misplaced**: target fact belongs to another kind of source (see `Homes`).
     Move it to its home, merging it there.
2. Mark `external` pair whose other source is outside repository; fix only repository side.
3. Pick winning side of conflict or inconsistency from code, tests or fact's home, quoting it.
   No such evidence: write no side, ask in Step 8.
4. Keep fact in source `Homes` gives it; none between them: in one reaching more phases.
5. Source keeping partial fact is outside target and not its home: merge nothing into it.
   Cut from copy only part that source states; reword rest.
6. List in `Kept`, as outside target, every other fix needing a file target does not hold.
7. Mark cut `on demand` when source keeping it misses a phase copy reaches, naming those phases.
8. Cut from plugin skill or agent only a copy its own files hold: it runs in other repositories.

### Step 7: Apply the fixes to copies of the files in a temporary folder and verify them

- Copy each file to edit to folder made with `mktemp -d`, keeping its path; fix copy.
- Cut duplicate whole, with its sentence, list item or fenced code block; leave no pointer to its source.
- Write each rewritten sentence in language, terms, voice, layout and line wrapping of its file.
- Move misplaced fact into section of its home holding its kind, never into new section of its own.
- Cut empties section: remove its heading too, unless Step 6 found link to it: then list fact in `Kept`.
- Of frontmatter, edit only `description`; list finding in any other field in `Kept`.
- Never edit text a test or tool of Step 6 matches; list its finding in `Kept`.
- Compare each copy with its original:
  ```sh
  diff -u "$original" "$copy"
  ```
- Restore every removed or reworded line belonging to no finding.
- Undo every added line belonging to no finding, and every fact a rewrite states that no source states.
- Reread each copy whole; fix every sentence a cut left pointing to text that is gone, such as "as above".

### Step 8: Show the findings and the diff, and wait for the confirmation

- Show `Conflicts`, `Inconsistencies` and `Misplaced` first, each with side written and its evidence.
- Show diff of each copy, marking each `on demand` cut with phases it would leave.
- Name files with uncommitted changes.
- Name files workflow or hook protects from edits: user applies their diff by hand.
- Ask once which files to write and which side wins each open conflict.
- Same question: ask whether to cut each `on demand` duplicate, keep it or replace it with pointer.
- Pointer: one short sentence naming file and section of source that keeps fact.
- Apply answers to copies, repeat checks of Step 7, show again only diffs they change.
- Restore in copies fixes user declines; list them in `Kept`.
- Write only files user confirms; user declines: write nothing.

### Step 9: Write the confirmed files over the originals, run the checks and report

- Write each confirmed copy over its original.
- Hook denies edit, as for protected file: leave original, give its diff in `Pending`.
- Run tests or tools of Step 6 that read files; file breaks them: restore its original.
- After editing workflow file or rules folder: run checks `AGENTS.md` or `CLAUDE.md` give.

## References

### Sources

AI folder: one project names in `AGENTS.md`, `CLAUDE.md` or session, `ai/` by default.
Rules folder: one project names same way, `rules/` below AI folder by default.

From repository, tracked by git, edited only when in target:

- `AGENTS.md` and `CLAUDE.md` of any folder.
- Skills and agents, with their supporting files.
- Markdown files of AI folder the workflow injects or a skill reads, such as context files and plans.
- Rules folder and agents' workflow file, with text and files each of its entries injects.
- Messages workflow gives when it blocks an action: agent reads them as instructions.
- Files a source imports with `@` and files a skill or agent step tells to read, such as design doc.

List files with this command, `ai/` replaced by AI folder.
Set `$rules` to rules folder when outside AI folder, and `$workflow` to workflow file:

```sh
git ls-files -- '*AGENTS.md' '*CLAUDE.md' '*/skills/*' '*/agents/*' 'ai/*' ${rules:+"$rules"} \
  ${workflow:+"$workflow"} .claude/settings.json .codex/hooks.json
```

Then add files of last item above, found by reading `@` imports and steps of each source listed.
Of AI folder Markdown files, such as plans, reports and tasks, keep only those a phase receives.

From outside repository, read only:

- `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, and skills and agents of user and of enabled plugins.
- Enabled plugin: one `enabledPlugins` sets to `true` in settings.
  First file setting it wins: `.claude/settings.local.json`, `.claude/settings.json`, `~/.claude/settings.json`.
- Of enabled plugin, only version at its `installPath` in `~/.claude/plugins/installed_plugins.json`.
- Skip enabled plugin whose `name` a repository `.claude-plugin/plugin.json` holds: it is a copy.
- Of skill or agent no phase runs, only its `description`: all session receives of it.
- Context hooks, harness and organization gave this session, quoted from this session.

### Phases

Find them in agents' workflow file and in skills that launch agents.
Find what hooks inject in `.claude/settings.json` and `.codex/hooks.json`.

- **Session**: main session at its start.
  Receives global and root `CLAUDE.md` with imports, or `AGENTS.md` for Codex.
  Also receives descriptions of every enabled skill and agent and what hooks inject at start.
  Receives subfolder `AGENTS.md` or `CLAUDE.md` only `on demand`, when it reads a file of that folder.
- **Skill**: one per skill user or workflow runs.
  Receives session, its `SKILL.md`, files its steps read and what workflow injects when it starts.
- **Agent**: one per agent a skill launches, in clean context.
  Receives its agent file, prompt skill passes and files its steps read.
  Also receives what workflow injects when it starts.
  Count root `CLAUDE.md` in it to find conflicts, never as source that keeps a cut.
- **Event**: what workflow injects or blocks on commit, edit, command or end of turn.
  Belongs to every phase where that event fires.

Source not reaching every phase a copy reaches keeps that copy only `on demand`.

### Homes

Source of each kind of fact; fact elsewhere is misplaced:

- How to write code: rules folder, which skill `rule` writes.
- Agents' workflow, its phases and gates: workflow file, which skill `workflow` writes.
  Never move fact into these two: leave it, name in `Misplaced` skill that writes it.
- What applies to whole project: root `AGENTS.md`, or `CLAUDE.md` when no `AGENTS.md`.
- What applies to one folder: its `AGENTS.md` or `CLAUDE.md`.
- What applies to one phase only: skill or agent of that phase, or file workflow injects into it.
