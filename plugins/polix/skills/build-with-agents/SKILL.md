---
name: build-with-agents
description: >
  Implements a plan task by task, unattended: subagent builder builds each task, reviewer notes findings without
  iterating, build commits it. Then verifier checks whole plan, and build asks user to triage findings until they
  close plan. Never pushes. Runs only when user or project workflow asks for it.
user-invocable: true
disable-model-invocation: false
argument-hint: "[plan and optional first task, e.g. add-retries.md T3; empty to take it from the conversation]"
---

# Building

Run plan to its end, unattended, until it reaches `review`, or `blocked` for what only a person can solve.
You coordinate, never build: each task runs its own cycle, so every agent sees one task.
Plans, rules, reports and tasks folders: those project names in `AGENTS.md`, `CLAUDE.md` or session.
None named: `ai/plans/`, `ai/rules/`, `ai/reports/` and `ai/tasks/` below root.

## Requirements

- Plan file in plans folder, as skill spec writes it: Markdown with YAML frontmatter whose map `tasks` holds ids
  `T1`, `T2`... and whose map `acceptance` holds ids `AC-01`, `AC-02`....
  Read body as prose; find each task, criterion and literal by its id, never by exact form of a heading.
  Plan title: heading `#` of its body.
  No plan: stop; never build without a plan nor write one yourself.
- [pass.md](pass.md), template of pass file, next to this file.
  Missing: stop, tell user.
- Subagents `builder`, `verifier` and `reviewer`, as `<plugin>:builder` when a plugin provides them.
  Missing: read `builder.md`, `verifier.md` and `reviewer.md` in `../../agents/`, next to this skill.
  Follow each yourself when its turn comes.
  Rules of this skill win over theirs, and checks are not independent: say so in report.

## Input

- **Plan**: path from arguments, or plan named, written or discussed in conversation.
  Neither: list plans of plans folder, ask user which one; never pick yourself.
- **From**: task from arguments, as `T3` or `3`, to start there.
  None: first task whose status in `tasks` is not `done`, so a task `departed` or `blocked` is tried again.
- **Clean tree**: run `git status --porcelain`.
  Changes other than plan file, its pass files and task file its `reference` names: stop, ask user to commit or
  stash them.
  Never stash, commit nor discard them yourself.
  Only plan `in-progress` or `blocked` starts with changes: they are work of run it resumes (see `Resume`).
- **Approval**: plan with `status: planned` is not approved.
  Stop, ask user to approve it; never approve it yourself.
- **Resume**: plan `in-progress` was interrupted; plan `blocked` waited for a person.
  Resume either where it stopped (see `Resume`); files of earlier passes stay.
  Plan `review` waits for user: skip Steps 2 to 8, go to triage of Step 9 (see `Triage`).
  Plan `done` is closed: tell user, stop.
  Plan `approved` builds from `From`, tasks a person added after a `review` included.

## Output

- **Plan**: path of plan file, its `status` and branch it was built on, current one.
- **Tasks**: each task with `status`: `done` with evidence and commit, `departed` or `blocked` and why.
- **Commits**: each commit of run, short hash and subject; none pushed.
- **Changes**: files changed, by task and by finding.
- **Acceptance**: each AC with `met`, `not met`, `not verified` or `pending` and evidence.
- **Findings**: findings reviewer noted in this run, for user to triage (see `Findings report`).
- **Stats**: build in figures (see `Stats`).
- **Blockers**: plan ends `blocked`: each reason and what a person must do to clear it; or "none".
  Name uncommitted changes run left, and task or final verification they belong to.
- **Pending**: manual checks and failures not caused by change.
  Also changes `AGENTS.md`, `CLAUDE.md` or a protected file need, and each subagent you stopped (see `Limits`), with
  its task or iteration; or "none".
- **Next step**: plan `review`: triage question, right under report (see `Triage`).

## Limits

- Ask only in `Input`, before Step 3, and in triage of Step 9: between them, never ask user nor wait for answer.
  Decide what is open from plan, code and rules; record it in `Pending`.
- Never end turn before Step 8: subagent returning, failed check or long run is never the end.
  Run ends only when user closes plan, or a loop stops (see `Task cycle` and `Final verification`).
- Before launching a subagent and before every commit, no earlier subagent may still run.
  Stop each one still running with `TaskStop`, note it in `Pending` with its task or iteration, go on.
  Never run two builders at once, nor a builder with reviewer or verifier of a later step.
- Never edit code yourself: only builder changes it, except in fallback of `Requirements`.
  Edit only plan frontmatter, never its body nor a project doc.
  Of frontmatter, edit its `status`, status of each task in `tasks` and each criterion in `acceptance`, and fields
  of `stats` (see `Plan stats`).
  Write pass files (see `Passes`): their `status`, status of their findings, and body.
  Set plan `done` only when user closes it in triage (see `Triage`).
- Edit frontmatter with targeted edits that keep it valid YAML, never rewriting plan whole.
- Commit only as `Commits` says, each task and each round of `final`: never push, stash, reset, amend, rebase nor
  create branches, nor switch branches: plan builds on current branch.
- Write status and evidence of tasks and findings as builder reports them, never your own.
  Still, count nothing verified on builder's word: only verifier report closes whole plan.
- Never send task back to builder for a reviewer finding, nor launch builder on one: only note it for user.
- Never run a command that installs, generates or formats, even when plan or `AGENTS.md` lists it.
- Add findings verifier, reviewer and failed commit report as they are: none of your own, none dropped.

## How to operate

Copy this checklist and track your progress:

```text
Build progress:
- [ ] Step 1: Resolve plan, clean tree, approval, first task and resume (see `Input`).
  Read plan whole, and its pass files when it has any (see `Passes`).
- [ ] Step 2: Show user tasks to build, in order; go on without waiting.
- [ ] Step 3: Set plan `in-progress` (see `Status`), its `stats.start` and `stats.iterations` (see `Plan stats`).
  Take start of this run, say it to user (see `Timeline`).
- [ ] Step 4: Run cycle of each task from `From`, in order (see `Task cycle`).
  Cycle stops: go to Step 6.
- [ ] Step 5: Verify whole plan, fix until nothing open or loop stops (see `Final verification`).
- [ ] Step 6: Set plan `review` or `blocked` (see `Status`).
  Set its `stats.end`, `stats.duration`, open entry of `stats.timeline` and `stats.code` (see `Plan stats`).
  `review`: commit plan and what final verification fixed (see `Commits`).
- [ ] Step 7: Gather build stats (see `Stats`).
- [ ] Step 8: Report (see `Output`); plan `blocked`: stop, return control to user.
- [ ] Step 9: Plan `review`: triage its findings with user until they close it (see `Triage`).
```

## References

### Task cycle

Run each task from `From` to last, one at a time, in order; skip a task `done`.
Each builder pass on task has its own file (see `Passes`).

1. **Build**: launch builder on task (see `Models` and `Builder prompt`).
   Write its report in file of its pass (see `Builder report`).
2. **Retry**: builder left task `not started` or `departed`: launch it once more on task, in a new pass, write its
   report.
3. **Stop**: cycle stops when task is `blocked`, or still not `done` after retry.
   Each reason goes to `Blockers` with what a person must do.
   Task work stays uncommitted, no later task is built, commits of earlier tasks stay.
4. **Review**: launch reviewer on task once, wait for it (see `Reviewer prompt`).
   Never launch verifier in a task, whatever its `risk`.
   Note each finding of its report in file of last pass of task, as it is, status `noted` (see `Iteration`).
   Set that file `status: checked`.
5. **Close**: stop any subagent still running (see `Limits`), commit task (see `Commits`), go on with next task.

### Final verification

Once every task committed, check whole plan; repeat until verifier leaves nothing open:

1. **Check**: launch verifier with `Task: final` (see `Verifier prompt`).
   After an iteration of `final`, launch reviewer with `Task: final` in same message, so they run in parallel (see
   `Reviewer prompt`); before first iteration, nothing uncommitted for it to review.
   Wait for both; set file of pass builder worked on, if any, `status: checked`.
   First check has no builder pass: write file `final` of round 0 once verifier returns, `status: checked` (see
   `Passes`).
2. **Criteria**: set every criterion from verification (see `Acceptance criteria`).
3. **Open**: verifier findings, its criteria `not met` among them.
   Note reviewer findings, as in `Task cycle`, in file of pass it reviewed: they never open anything.
   Leave out finding builder skipped twice for same reason: it goes to `Pending`.
4. **Done**: nothing open: loop ends.
5. **Stop**: after two iterations that fixed nothing, or after three iterations of `final` in this run.
   Each reason goes to `Blockers`; last round stays uncommitted, round commits stay.
6. **Iteration**: otherwise, add iteration of `final` with what is open (see `Iteration`).
   Stop any subagent still running (see `Limits`), commit round with it (see `Commits`), so next review reads only
   what next round changes.
   Launch builder on it, write its report in its file, set it `status: built`, back to 1.

### Passes

Each build pass on a task or on final verification has its own file next to plan, from [pass.md](pass.md).
Name: plan path without `.md`, then task in lowercase or `final`, then round:

- `<plan>.t3.md`: first pass of T3, round 0, builder builds from plan.
- `<plan>.t3.rev1.md`, `<plan>.t3.rev2.md`...: each later pass of T3, round 1, 2..., numbered within its task.
  That is retry of task not done, or fix of a commit hooks rejected.
- `<plan>.final.md`: first check of final verification, round 0, with criteria evidence.
- `<plan>.final.rev1.md`, `<plan>.final.rev2.md`...: each iteration of final verification.

Task, or `final`, that already has files, from a run that resumes or retries it: takes next round for every new
pass, its first one included.
Write file once its pass starts; fill body as reports come back.
Never edit file of earlier pass but its `status`, nor delete one.

File frontmatter:

- `plan`: plan path, in the one form of `Commits`.
- `task`: task id, as `T3`, or `final`.
- `round`: `0` for first pass, else its number in its task.
- `status`: `open` while builder works on it, `built` once it returns, `checked` once checks ran.
- `date`: today as YYYY-MM-DD.
- `findings`: map of each `FND-NN` of pass to its status; `{}` without findings.
  `noted` for reviewer finding, waiting for user.
  `open`, then `fixed` or `skipped`, for finding builder fixes: verifier's, or rejected commit.

Body holds report text, in order of pass.md: `Task`, `Findings`, `Acceptance`.

### Iteration

Finding goes in pass file as item of its `Findings`, with status in `findings`:

- Id `FND-NN`, numbered across whole plan: highest of plan's pass files plus one.
  Reviewer `F<n>` is local to its report: map each to its `FND-NN`, never keep it.
- `Source`: `review`, `verification` or `commit`.
- `Kind`: area of verification finding, severity and category of review one, or check that failed commit.
- `Where`: `file:line` or plan id it is about.
- `Problem` and `Fix`: what is wrong, with instances and evidence, and what to change, from report.
- `Repeats`: `FND-NN` of earlier pass report says finding repeats, or `none`.
- `Fix by`, `Pros` and `Cons`: from finding's row in reviewer `Triage`; `none` for verification or commit finding.
- Its `Evidence`: "None." while `noted` or `open`; fixed or skipped one: builder report.

Copy each finding from its report as it is, `Repeats` included: never merge, reword nor judge it.
Criteria go to plan `acceptance` and file of `final`, never to findings.

Iteration: one builder pass on findings to fix, in a new file with round past last one.
Opens `status: open`, each finding to fix `open`: verifier's in an iteration of `final`, or failure of rejected
commit (see `Commits`).
Set each `fixed` or `skipped`, with why, from builder report.

First pass of T3, whose review noted one finding, as `<plan>.t3.md`:


````markdown
---
plan: ai/plans/add-retries.md
task: T3
round: 0
status: checked
date: 2026-11-14
findings:
  FND-01: noted
---

# T3, first pass: Export the rows in order

## Task

done
`go test ./internal/export -run '^TestExportRows$'` failed before the change and passes.
The verification of the plan passes.

## Findings

### FND-01: major, test, internal/export/writer_test.go:31

- **Source**: review
- **Kind**: major, test
- **Where**: internal/export/writer_test.go:31
- **Repeats**: none
- **Fix by**: auto
- **Pros**: the test catches rows exported out of order.
- **Cons**: one test case to add; left as is, an unsorted export passes.

**Problem**

TestExportRows compares the rows as a set, so it passes with the rows unsorted, against LIT-04.

**Fix**

Compare the rows in order, with a case whose input comes unsorted.

**Evidence**

None.

## Acceptance

None.
````

### Commits

Each commit also holds plan file and its pass files.
Git ignores plan file (`git check-ignore -q <plan>`): commits leave it and its pass files out.
`<path of the plan>` of every line `Plan:` has one form, whatever form arguments gave.
Relative to repository root (`git rev-parse --show-toplevel`), `/` as separator, such as `ai/plans/add-retries.md`:
never bare filename, absolute path nor `./` before it.

- **Task**: once its review ran.
  Subject `T<N>: <title of the task>`, then body with summary and line `Plan: <path of the plan>`.
- **Round**: in final verification, once its checks leave something open and loop goes on, after its iteration is
  added.
  Subject `Final rev<R>: <title of the plan>`, with round of iteration it opens.
  Body with `FND-NN` of that iteration, then line `Plan: <path of the plan>`.
  Round that stops its loop is never committed: stays uncommitted for `Blockers` and `Resume`.
- **Final**: at Step 6 when `review`: subject `Final: <title of the plan>`, body with `FND-NN` final verification
  fixed, or "Nothing to fix.", and line `Plan: <path>`.
- **Close**: user closes plan in triage: subject `Close: <title of the plan>`, line `Plan: <path>` as body.
- `git status --porcelain` shows nothing, as with ignored plan and nothing changed: no round nor final commit; say
  so in `Commits` of `Output`.
  Round without its commit adds nothing to next review; loop goes on as if it had committed.

How to commit:

1. Write entry of task, or of `final`, in `stats.timeline` (see `Timeline`), so commit holds it.
   Round commit skips this step: writes no entry.
2. List changed and untracked paths with `git status --porcelain`.
   Stage them by path with `git add <paths>`, never `git add -A`, `-a` nor a path after `git commit`.
3. Commit with `git commit -m "<subject>" -m "<body>"`, run by its name and ending the line.
   Message holds only those lines: no trailer, no attribution.
   Never pass `--no-verify`: project hooks are part of checks.
4. Hook blocks commit with reminder it gives only once, such as updating docs: commit again once.
5. Hook or check fails commit: failure is a finding with `source: commit`.
   - Task commit: add iteration of task with that finding, launch builder on it once, commit again; reviewer does
     not review that pass, since hook checks it.
     Commit fails again: stop cycle as its step `Stop` does.
   - Round or final commit: add finding to iteration round opens, or to a new iteration of `final`, go on with its
     loop: counts toward its limit.
     Failed round commit leaves round uncommitted; review after it reads both rounds.
   Finding with `source: commit` is fixed once next commit of task, or of `final`, passes.
   Entry of step 1 stays: next commit of task, or of `final`, writes its `end` and `duration` again.
6. Block asks for what only a person can do: stop loop as `Task cycle` does.
7. Take short hash with `git rev-parse --short HEAD` for `Output`; never push.

### Resume

Plan `in-progress` was interrupted, one `blocked` stopped; branch commits say which tasks are closed.

- Read frontmatter of plan's pass files.
  Last file `open`: launch builder on it; `built`: run its checks.
- Otherwise, uncommitted changes belong to first task without its commit `T<N>: ` in
  `git log --format=%s $(git merge-base HEAD <base>)..HEAD`, or to `final` when every task has one.
  Go on with cycle of that task from its step `Review`, or with final verification, on them.
- Round commit, `Final rev<R>: `, is work of final verification, which is not closed.
- Otherwise, run cycle from `From`, or final verification when every task is `done`.
- Task `blocked` in earlier run was cleared by a person: stop on it only when a builder of this run reports it
  `blocked` again.
- Base: base branch `AGENTS.md` or `CLAUDE.md` names.
  None: branch `git symbolic-ref --short refs/remotes/origin/HEAD` names without `origin/`, else `main`.

### Plan stats

Fields of `stats`, at plan root, cover every run, resumed one too.

- `start`: at Step 3, current time from shell, as `YYYY-MM-DDTHH:MM:SS+HH:MM` with local offset.
  Take it from a command, such as `date -Iseconds` or `Get-Date -Format "yyyy-MM-ddTHH:mm:sszzz"`; never guess.
  Set it only when `none`: resumed plan keeps `start` of its first run.
- `end`: at Step 6, current time same way; later run of plan writes it again.
- `duration`: `end` minus `start`, as `1h 05m 12s`; includes time plan stood interrupted.
- `iterations`: at Step 3, build runs on plan: `1` when `none`, else one more.
  Every run counts, resumed one too; not the number of iteration files of plan.
- `timeline`: time each task and final verification took in each run (see `Timeline`).
- `code`: at Step 6, `files` changed and `lines` added plus removed on branch, plan left out.
  Build commits moved `HEAD`: measure against base of `Resume`.
  Take them from `git diff --shortstat $(git merge-base HEAD <base>) -- . ':(exclude)<plan>'`.
  Add untracked files of `git ls-files --others --exclude-standard`, each line counted as added.
  Never stage them to measure.

```yaml
stats:
  start: 2026-11-14T21:05:40+01:00
  end: 2026-11-14T21:48:02+01:00
  duration: 42m 22s
  iterations: 2
  timeline:
    - id: T1
      start: 2026-11-14T21:05:40+01:00
      end: 2026-11-14T21:12:03+01:00
      duration: 6m 23s
      files: 2
      lines: 146
    - id: T2
      start: 2026-11-14T21:12:03+01:00
      end: 2026-11-14T21:20:15+01:00
      duration: 8m 12s
    - id: T2
      start: 2026-11-14T21:31:40+01:00
      end: 2026-11-14T21:44:10+01:00
      duration: 12m 30s
      files: 5
      lines: 214
    - id: final
      start: 2026-11-14T21:44:10+01:00
      end: 2026-11-14T21:48:02+01:00
      duration: 3m 52s
  code:
    files: 7
    lines: 360
```

First run stopped `blocked` on T2; second closed it and ran final verification.

### Timeline

`stats.timeline` holds one entry per stretch of work of a run on a task or on final verification, in order.
Never edit nor remove entry of earlier run.

- `id`: task id, as `T3`, or `final`.
  Task worked on in several runs: one entry per run, all with its id.
- `start`: when run began the work, from a command as `stats.start`.
  It is `end` of previous entry of this run, or start of this run for its first entry.
  Start of this run: current time at Step 3; say it to user then, so a context summary keeps it.
  Time plan stood interrupted counts in no entry.
- `end`: current time from a command, taken right before commit that holds entry.
  - Task: at step 1 of `How to commit` of its commit `T<N>: `.
  - Final verification: `stats.end`, written at Step 6, also when there is no final commit.
  - Task or final verification run stops on, when plan ends `blocked`: `stats.end`, at Step 6.
- `duration`: `end` minus `start`, as `stats.duration`.
- `files` and `lines`: only in entry written at commit `T<N>: ` of a task, change of whole task.
  Measure them at step 1 of `How to commit`, as `stats.code` but against task base, plan excluded:
  `git diff --shortstat <task base> -- . ':(exclude)<plan>'`, plus lines of its untracked files.
  Every other entry, of earlier run, of a stop or of `final`, has neither.

Run interrupted before Step 6 leaves no entry for task it was on: next run measures it from its start.
Plan without `timeline` gets it as `[]`.

### Models

Launch each subagent with `model` and `effort` of its item in plan `agents`.
Its item: one whose `name` is its name, with or without plugin prefix (`builder`, `<plugin>:builder`).
Both values go as launch options.

- Leave out option whose value is `inherit`, and both for agent without item.
  Same for plan without `agents`: agent frontmatter then decides.
- Two items of one name: use first, say so in `Pending`.
- Value launch does not take: leave that option out, say so in `Pending`.
- Fallback of `Requirements` has no launch: values do not apply; `Stats` says so.

### Builder prompt

Send builder this block, in language of session:

```text
Plan: <path of the plan file>
Task: <id and title of the one task to build, or "none" when it works on an iteration>
Base: <the short hash of the task base, or "none" with final>
Iteration: <the path of the file of the iteration to work on, its task and findings, or "none">
```

Task base: commit task started from: build commits a task only once, so it is `HEAD` while task runs.
Take `git rev-parse --short HEAD` right before first builder of task in each run; keep it for its cycle.
Every pass of task, retry and fix of rejected commit included, gets same one.

### Builder report

Write builder report in file of pass it worked on (see `Iteration`).

- **Task**: set task status in plan `tasks` as builder reports it, `done`, `departed` or `blocked`.
  Write its evidence under `Task` of file; task `not started` keeps its status, and `Task` says why.
- **Findings**: per finding of its `Findings`, set status in file `findings`, `fixed` or `skipped`, and write its
  evidence under finding's `Evidence`.
- **Departures**: add each item of its `Departures` to evidence of task or finding it names.
  Write it as line `Departure: <what the builder did and why>`.
- **Baseline**: only when builder reports a baseline, as its project method may ask: add to task evidence line
  `Baseline: <its failures>`.
  Take failures its `Verification` reports under `Baseline`, or write `Baseline: none`.
- Write each evidence one sentence per line, in builder's words.
- Task or finding of prompt report leaves out keeps its status: say so in `Pending`.

### Verifier prompt

Send verifier this block at final verification, its only launch, in language of session:

```text
Plan: <path of the plan file>
Task: final
Previous: <the path of the file of the iteration the builder just worked on, or "none">
Skipped: <the `FND-NN` of that iteration the builder skipped, with why, or "none">
```

### Reviewer prompt

Send reviewer this block, in language of session:

```text
Plan: <path of the plan file>
Task: <the id of the task whose cycle runs, or "final" for the fixes of the final verification>
Previous: <in the final verification, the path of the file of the iteration the builder just worked on; else "none">
Skipped: <the `FND-NN` of that iteration the builder skipped, with why, or "none">
Repeats: <the `FND-NN` that a later finding of the passes `Repeats`, with the guarantee they break, or "none">
Rules: <the path of the folder of rules, or "none" when it does not exist>
```

### Status

Edit only `status` of plan frontmatter:

- `in-progress` right before first builder.
- `review` at end when two things hold, with or without findings noted.
  Every task `done` in `tasks` and has its commit.
  Final verification left nothing open: every AC `met`, or manual `not verified` with its steps in `Pending`.
  Verifier finding a builder skipped twice for same reason does not hold it.
- `blocked` at end otherwise.
- `done` only when user closes plan in triage (see `Triage`).

### Triage

Plan `review`: ask user what to do with its findings; repeat until they close it:

1. **Ask**: right under report, ask one question as text with template of `grill-me`
   ([question.md](../grill-me/question.md)), saying findings are just above it.
   Plan already `review` at Step 1: first give findings as `Findings report` says.
   Options:
   - **Fix all**: every `blocking` and `major` finding still `noted`; recommended when there is one.
   - **Fix auto**: every finding still `noted` with `Fix by: auto`, whatever its severity.
   - **Fix some**: user names them, by `FND-NN` or in their words.
   - **Close**: recommended when no `blocking` nor `major` finding still `noted`.
   Never offer to leave plan in `review` for later: triage ends only when user closes it.
2. **Fix**: add iteration of `final` whose findings are those user chose, each copied from file of pass that noted
   it, `Repeats` naming that `FND-NN` (see `Iteration`).
   Mark each chosen finding `open` in file that noted it, then `fixed` or `skipped` as iteration closes it.
   Set plan `in-progress`, run `Final verification` from its step 6, then Steps 6 to 8 again, ask again.
   Loop stops: plan ends `blocked`, as at Step 6.
3. **Close**: set plan `done` (see `Status`), commit it (see `Commits`), say its hash, stop.

### Findings report

Give in `Findings` of `Output` those reviewer noted in this run, from its pass files:

- `blocking` and `major` in detail, grouped by root cause: one item per cause, with severity, `FND-NN` and
  `file:line` of each instance, problem and fix direction.
  Group two findings only when one fix closes both; otherwise each gets own item.
- `minor` only counted, with paths of pass files holding them.
- Then one table of every finding still `noted`, one row each, `|` escaped as `\|` in a cell:
  `FND-NN`, severity, `file:line`, `Fix by`, `Pros`, `Cons`.
- "none" when reviewer noted nothing.

### Acceptance criteria

Only final verification evaluates criteria; after each of its checks, take them as they are:

1. Each AC `met`, `not met` or `not verified`, with evidence; manual step goes to `Pending` for user.
2. Set status of each criterion evaluated in plan `acceptance`, again on every run.
   Write its evidence, verification's, under `Acceptance` of pass file of `final` it checks: round 0 for first check,
   else iteration builder just worked on.
3. Criterion no verification evaluated keeps `pending`.

### Stats

Give figures of this run, from plan and git, as short list:

- **Iterations**: those of this run, and plan total: plan pass files from round 1 on.
- **Tasks**: done, departed and blocked, of total, and commits of run.
- **Criteria**: met, not met, not verified and pending, of total.
- **Findings**: reviewer's noted ones by severity, and others found, fixed and skipped, by `source`.
- **Agents**: how many times builder, verifier and reviewer ran, and model and effort of each.
- **Time**: `start`, `end` and `duration` of plan `stats`, and its `iterations`, build runs.
  Below it, one line per task and `final` with an entry in `timeline`, in plan order.
  Each line: its time, sum of its entries, and that time as share of sum of every entry, rounded to whole percent.
  Also its iterations: plan pass files for its id from round 1 on, across every run.
  Say shares are rounded.

```text
- Time: 2026-11-21 16:57 to 17:44, 47m 31s, 2 runs
  - T1: 5m 01s (11%), 0 iterations
  - T2: 12m 20s (26%), 1 iteration
  - T3: 22m 20s (48%), 0 iterations
  - T4: 6m 15s (13%), 0 iterations
  - final: 1m 04s (2%), 2 iterations
```
- **Code**: `files` and `lines` of `code` of plan `stats`, and lines added and removed apart.
