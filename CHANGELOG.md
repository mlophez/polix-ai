# Changelog

All notable changes to polix are recorded in this file.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and polix follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).
A 0.x release may still change the format of `polix.yaml`; `requires:` lets a repository pin the oldest polix it needs.

## [Unreleased]

### Changed

- Breaking: the names of the conditions `skill` and `started` are skill globs compared with the whole full name of
  the skill, prefix of its plugin included: `*` matches any text, colons included, with case. A name without prefix
  no longer matches the same skill inside a plugin, so `spec` matches only `spec`: rewrite it as `*spec` to match
  both, or as `*:spec` for any plugin.

### Added

- `guardrails.forbidden_skills` lists the skills no one starts, each a `pattern`, a skill glob of the full name, and
  an optional `reason`: each item expands into a `block` first on `skill`, so a typed skill is refused with its
  prompt and a skill the agent calls is refused with the reason. A typed skill comes as typed, so `/code-review`
  comes as `code-review` even for the skill of a plugin: forbid it with `*code-review`. Without reason the message is
  `The skill {skill} is forbidden by polix.yaml.` polix only sees skills that start, so Codex never blocks one. A
  file that writes it sets `requires` to this release.

- `/polix:build` implements an approved plan, or a brief `/polix:grill-me` confirmed, in the session itself, without
  `polix:builder`: once every task is built it launches `polix:reviewer` and `polix:verifier` (only `polix:reviewer`
  for a brief) on the whole change, asks the user once which findings to fix and fixes them, and never commits. It
  keeps only the statuses of the plan, its tasks and its criteria: no passes nor `stats`.
- `/polix:architecture` measures the architecture of the repository, or of the paths and dimensions given, in nine
  dimensions scored 1 to 5 by a rubric: cohesion, coupling, growth, replaceability, dependencies, conformance,
  testability, simplicity and agent-safety. It computes the metrics of the graph of imports and of the history with
  the tools of the language, or marks them `approximate`, and writes one report to the folder of reports with
  prioritized recommendations, two or three possible solutions for each high one, and changes nothing else. It is
  critical: every dimension names its main weakness, conformance challenges the declared architecture itself, and
  the report always lists the agent traps (where an agent that edits the code will err and no check fails) and the
  cases no module handles, each with the strongest guard that would close it.
- `/polix:think` thinks a doubt or a topic through with the user in free conversation, before any idea or task
  exists; it changes nothing unless the user asks for it.

## [0.18.0] - 2026-11-27

### Changed

- The old `/polix:build`, which runs `polix:builder` task by task and commits each task, is now
  `/polix:build-with-agents`, with the same behaviour.
- `polix rules check` validates the rules and their format by default, as `polix rules fmt --check` does, and runs
  no check: a file not formatted fails with `<file> is not formatted: run polix rules fmt`, and a file the formatter
  cannot read names its error. Without `--run` the summary counts the checks it did not run. Pass `--run` to also run
  the checks of the deterministic rules, which only run once every file is formatted. This breaks CI that runs
  `polix rules check` to run the checks: change it to `polix rules check --run`. `--changed` now needs `--run`.

## [0.17.0] - 2026-11-27

### Changed

- The skill `/polix:add-rule` is now `/polix:rule`, with no alias: it loads on its own when a rules file is edited.
  It first audits every rule (fields, atomicity, duplicates, contradictions, wording, deterministic or review,
  scope, check and references), asks about each finding alone, and then adds or removes the rules you ask for.
- Every rule of the folder of rules declares `id`, `kind`, `subject`, `description`, `scope` and `deterministic`, and
  `check` when deterministic. `kind` is one of `layout`, `dependency`, `declaration`, `naming`, `purity`, `data`,
  `flow`, `metric`, `testing`, `docs`, `convention` or `unknown`; `subject` is free text. `polix rules check` stops
  before running any check on a rule that misses a field, and `polix doctor` reports it. The hooks still inject
  every rule. Migrate your rules with `/polix:rule`.
- `retired.yaml` is no longer read: `polix rules check` and `polix doctor` report it, so delete it. A deleted rule
  frees its id.
- `polix config check` validates only `polix.yaml`: it no longer reads the rules, warns about
  `polix rules check --changed` nor counts rules in its summary. For that reason `check_polix_files` runs it only on
  a commit that stages `polix.yaml`; a commit that stages a rule no longer validates it, so run `polix rules check`
  in CI.

## [0.16.2] - 2026-11-27

### Changed

- `/polix:build` triages the findings with the user once the plan reaches `review`: it asks, round after round, to
  fix all the `blocking` and `major` ones, fix the ones the user names, as an iteration of `final`, or close the
  plan, which it sets `done` and commits as `Close: <title>`. Run on a plan in `review`, it goes straight to the
  question.
- `/polix:spec` no longer closes plans: it only writes and adjusts them.

### Fixed

- `/polix:build` stops with `TaskStop` any subagent still running before it launches another one or commits, and
  lists each one it stopped under `Pending`, so two agents never edit the tree at once.

## [0.16.1] - 2026-11-26

### Fixed

- `/polix:grill-me` quotes the whole question template, options and recommendation included, so it renders as one
  block.

## [0.16.0] - 2026-11-26

### Changed

- `/polix:spec` writes the plan in Markdown again, `<plans>/<name>.md` from the `spec.md` next to it, instead of
  YAML: a YAML frontmatter holds the contract the build reads and writes (`branch`, `status`, `reference`,
  `artifacts`, `created`, `risk`, `agents`, `stats` and the maps `tasks` and `acceptance` with the status of each
  task and criterion), the heading `#` of the body is the title of the plan, and the body keeps every section and id of the plan (`LIT`, `CUJ`, `AC`, `CON`, `DEC`, `T`)
  as headings and lists, each journey opening with its story and each literal in a fenced block.
- `/polix:build` no longer writes evidence nor iterations in the plan: each pass on a task or on the final
  verification has its own file next to the plan, from the `pass.md` next to the skill, `<plan>.t3.md` for the first
  pass of T3, `<plan>.t3.rev1.md` for its first iteration, and `<plan>.final.md` and `<plan>.final.rev1.md` for the
  final verification, with the builder's evidence, the findings with their status and the evidence of the criteria.
  Its round commits are `T<N> rev<R>: ` and `Final rev<R>: ` instead of `T<N> ITER-NN: ` and `Final ITER-NN: `.
- `polix:builder`, `polix:verifier` and `polix:reviewer` read the plan's body as prose and find each item by its
  id, and read the files of the passes for the earlier findings and evidence; `polix:critic` reads the plan as any
  text and no longer parses it.
- A plan in YAML is no longer adjusted nor built: write it again with `/polix:spec`.
- `/polix:build` no longer iterates on the review of a task, the loop that kept stopping unattended builds:
  `polix:reviewer` reviews each task once and its findings are noted for the user (`noted` in the file of the
  pass), never sent back to the builder, and the task is committed.
  A task the builder leaves `not started` or `departed` gets one retry, and a commit the hooks reject gets one fix
  of the builder without a review; when either fails again, the plan stops `blocked`.
  The final verification keeps its loop of up to three iterations on the findings of `polix:verifier`, and the
  reviewer of its fixes only notes its findings too.
  The round commits of a task (`T<N> rev<R>: `) go away; only `Final rev<R>: ` remains.
- A built plan ends in the new status `review` instead of `done`: the report of `/polix:build` gives the
  `blocking` and `major` findings of the reviewer grouped by root cause and counts the `minor` ones, and
  `/polix:spec` on a plan in `review` closes it, setting it `done`, or adds tasks from the findings the user
  chooses, which `/polix:build` then builds.

### Added

- `/polix:synthesize` condenses a Markdown file in place: it cuts filler, repetition and what its reader does not
  need, keeps the frontmatter, headings, code blocks, links, layout and every instruction and fact, writes whole
  sentences as readable as the original, and checks against a copy of the original that nothing was lost.
  It writes the text following the good practices of Markdown of its `markdown.md`, and lists, without fixing them,
  the places where the original breaks them and fixing would change its layout.
  Only the user runs it, and it is the one skill that declares `effort: high` and `model: opus`.
- `/polix:improving-agent-context` maps what an agent receives in each phase of the flow (the session, each skill, each agent a
  skill launches and the events of the workflow) from the repository (`AGENTS.md`, `CLAUDE.md`, skills, agents, the
  Markdown files of `ai/` the workflow injects or a skill reads, the rules and the injects and blocks of
  `polix.yaml`) and from outside it (the global `CLAUDE.md`, the installed skills and the context of the hooks).
  It finds the duplicates, the conflicts within a phase, the inconsistencies between phases and the facts outside
  their home, and rewrites the repository as the user confirms: it cuts or merges each duplicate, rewrites the losing
  side of a conflict or inconsistency to the one the code, the tests or the home of the fact support (or the user
  picks), and moves a misplaced fact to its home. It works in copies, with the diff shown first, marking `on demand`
  a cut whose source misses a phase the copy reaches. The places to cross can be given after `against`.
  It touches only the sentences of a finding, never edits a source outside the repository, never cuts from a skill
  or agent of a plugin what only the repository holds, and reads of an installed plugin only its installed version,
  skipping the copy of a plugin the repository holds. Only the user runs it.

## [0.13.0] - 2026-11-22

### Added

- `/polix:brainstorming` explores the project and proposes new ideas to evolve it, and saves the ideas the user
  picks as tasks of type `idea` in the folder of tasks.
- `/polix:probe` explores one idea and returns a verdict on its viability (`viable`, `viable with conditions` or
  `not viable`) from its hypotheses, their cheap tests, its risks and its alternatives, editing nothing.

### Changed

- The skills of the plugin declare neither `effort` nor `model`: Claude Code held them only for the turn that
  invoked the skill, then resumed the ones of the session, so a skill now runs on the effort and model of the
  session. `build`, `review`, `audit`, `task` and `doctor` no longer ask for `sonnet` and run on the model of the
  session, which may cost more. `writing-skills` no longer writes either key, and a test of the package `plugins`
  rejects a skill that declares them. The agents keep `model` and `effort` in their frontmatter.
- `/polix:spec` states the size of each task as `expected_files`, the files it is expected to change with the
  callers that follow, and splits a task over 20 by behaviour, with a refactor first or by expand-contract, or
  records in `decisions` why it cannot. `polix:critic` reports a task over 20 with no decision that names it, as
  `major`. `/polix:build` records the `files` and `lines` the whole task changed in the entry of `stats.timeline`
  written at its commit.
- `/polix:spec` proposes the same `agents` at every risk level: the builder and the verifier on `sonnet`, the reviewer
  on `opus`, all three with `effort: medium`. `risk.level` no longer picks their models, and adjusting a plan keeps
  its `agents` even when its risk changes; a plan without `agents` gets these defaults.
- `polix:builder` builds any task of a plan, code, docs, configuration or data, in the way that best fits its work,
  and imposes no method by itself: no test first and no baseline. It runs the checks the plan names, its `tests`,
  the `verify` of the criteria it closes and the plan's `verification`, and a task without any check is `done` once
  its diff does what its `summary` and the `design` say. A repository that wants test first or a baseline injects
  them with an `inject` of `file` on `subagent_start` with the actor `polix:builder`, as this repository does with
  `ai/ctx/builder.md`. `/polix:spec` imposes no method of testing either, and takes the one of the project from an
  `inject` on `skill`; the `tests` of a task are optional, `[]` for a task no test can observe. `polix:critic`
  reviews only the coherence and the wording of a plan, and no longer asks for a failing `new` test per criterion.
  `/polix:build` writes the line `Baseline:` only when the builder reports a baseline.

- `/polix:build` commits each round of a task whose checks leave something open, right after its checks and before
  the builder fixes it, as `T<N> ITER-NN: <title of the task>`, or `Final ITER-NN: <title of the plan>` in the
  final verification, with the `FND-NN` of its iteration and `Plan: <path>` in the body. The round that closes a
  task is still `T<N>: <title>`, the only one that writes `stats.timeline`, and the one that closes the final
  verification is still `Final:`; the branch now holds one commit per round. A hook that rejects a round commit is a
  finding of that iteration, and the round stays uncommitted; a task that stops leaves its last round uncommitted,
  as before. `/polix:build` passes `polix:builder` the commit the task started from as `Base:`, the base version of
  a differential check, also where an older plan names `HEAD`.
- `/polix:build` no longer launches `polix:verifier` in each task: a task closes with `polix:builder` and
  `polix:reviewer` alone, in its first check and in its iterations, whatever its `risk`. The verifier runs only in
  the final verification, with `Task: final`, on the whole plan, the only check against it; the acceptance criteria
  stay `pending` until then, instead of being set at the last task that covers them. `polix:verifier` no longer has
  a mode for one task, nor takes `Base:`, and the final verification still stops after three iterations.
- A re-review of `polix:reviewer`, one whose `Previous` names an iteration, checks that the findings of `Previous`
  are fixed and reports only on the lines that iteration changed, its second pass included, instead of reviewing
  the whole task again; the first review of a task keeps its full procedure. Each new finding of a re-review carries
  `Origin: fix` when `HEAD` does not have the problem, or `Origin: earlier` when it does. `/polix:build` reopens the
  task only for an unfixed finding of `Previous`, a `blocking` finding or a `major` one of origin `fix`; the others
  wait in the `Pending` of its report, with their severity, `file:line`, origin and why, and do not keep the plan
  from ending `done`.
- `polix:reviewer` rates a bug on an edge case `major` only when it names a realistic input of the product that
  reaches it, in its `Evidence`; without one the finding is `minor`. It applies in every review, in plan mode and in
  change mode, so `/polix:review` rates such cases `minor` too.
- `/polix:build` stops a task, and the final verification, after three iterations of the run instead of five; it
  still stops after two iterations that fixed nothing.
- `/polix:grill-me`, run on its own, asks the next step once you confirm the brief: write a plan (it tells you to
  run `/polix:spec` in the same session, which takes the brief without interviewing again), implement the change
  in the session without a plan, or stop. It recommends a plan when the change does not fit one review or has a
  high-impact risk, or the step you already named. Invoked by `/polix:spec`, it asks nothing and returns the brief.
- `polix doctor` prints a report easier to scan: a header with the version, the checks grouped into Machine,
  Repository (with the root) and Agents, the area column aligned, the fix of a warning or failure on its own `→`
  line, and a count line `<n> ok · <n> warn · <n> fail`. In a color terminal the levels are colored symbols and long
  lines wrap at the width of the terminal; piped, in CI or with `NO_COLOR` they stay the words `ok`, `warn` and
  `fail`, without color nor wrapping. `polix doctor --hook` and the exit codes do not change.
- `polix config check` groups its problems into Workflow and Rules, with the hint of a newer polix as the fix of the
  last problem of Workflow and a count line; a valid repository still prints its single `ok:` line.
- `/polix:plan` is now `/polix:spec`, so it no longer clashes with `/plan`, the plan mode of Claude Code; it writes
  the same plan in the folder of plans. `polix install` and `polix update` remove `/polix:plan`: search your
  `polix.yaml` for `/polix:plan` and replace it with `/polix:spec`.
- `/polix:grill-me` returns a brief instead of a spec, with the same sections; `/polix:spec` reads the brief.
- `polix:critic` receives only the path of the plan file and reads nothing else, as the builder reads the plan: no
  brief, template, rules, sections of `/polix:spec`, round nor earlier findings. It reviews the plan against itself
  (undefined facts, contradictions, edge cases, traceability, the executor walk) and parses it; it no longer checks
  the coverage of the brief, the rules of the tasks, the keys of the template nor the form of the skill.
  `/polix:spec` launches it once instead of up to three rounds, and what it leaves open goes to `Pending`.
- `/polix:build` no longer updates the docs of the project: it has no docs step nor `Docs:` commit,
  `polix:builder` no longer edits the docs a task makes stale, and `polix:verifier` no longer reports stale docs.
  Update the docs yourself, or with a reminder of your `polix.yaml`, after the build.
- `/polix:build` no longer writes `stats.tokens`, which added the context size of each subagent at its end and left
  out the main session. It writes `stats.timeline` instead: one entry per run on a task or on the final
  verification, with its `start`, `end` and `duration`, written right before its commit; the time a plan stood
  interrupted counts in no entry. Its stats list each task and `final` with its time, its share and its iterations.
  `/polix:build` no longer moves the fields of a plan written before `stats` nor keeps iterations with `tasks`.
- `polix:builder` no longer receives `Rules` from `/polix:build`: it reads the rules of its task in the folder of
  rules `AGENTS.md` or `CLAUDE.md` names, else `ai/rules/`.
- `/polix:plan` proposes `effort: medium` for the builder, the verifier and the reviewer at every risk level;
  `risk.level` only picks their models, and the reviewer of a `high` risk runs on `opus` instead of `fable`.
- `/polix:grill-me` is the one interview of polix: it asks the what of a change and the how only the user should
  decide, explores the code, drafts the approaches, the cases and a pre-mortem, and returns a spec with fixed
  sections, editing nothing. It takes `Known` facts and an `Adjust` mode, and the model may invoke it.
  Its spec feeds `/polix:plan` or the agent that edits the code directly in the flow without a plan.
- `/polix:plan` no longer interviews: it invokes `/polix:grill-me` for the spec, for the decisions `polix:critic`
  finds and for the adjustments of the approval, and writes the plan from the spec and the code.
- `/polix:plan` creates the branch of a new plan with `git switch -c` before writing it, named as the plan file
  unless the repository gives a rule, and asks the user when the branch already exists.
- `/polix:plan` no longer self-reviews the plan before `polix:critic`: the critic takes over the checks that need
  more than the plan. It receives the spec, the template and the folder of rules, and checks that every item of the
  spec has its place, that every rule a task names exists, is not retired and none that applies is missing, that the
  keys follow the template with no placeholder, comment nor code left, and that the plan parses. It also receives the
  path of the skill and checks the criteria, tasks, tests, text and YAML against its sections `Acceptance criteria`,
  `High risk`, `Tests`, `Readability` and `Plan file`. Its new categories are `coverage`, `rules`, `format` and
  `form`, and it gets `Bash`, used only for the parse. The steps of `/polix:plan` after the plan file are now 6
  (critique), 7 (approval) and 8 (report).
- `/polix:build` builds a plan one task at a time: for each task `polix:builder` builds it, `polix:verifier` and
  `polix:reviewer` check only that task (the uncommitted change against `HEAD`), its findings go back to the builder
  in iterations of the task, up to five, and once the checks close it the build commits it as `T<N>: <title>`, with
  its summary and the plan. The verifier of a task evaluates only the criteria whose last covering task it is. After
  the last task the build updates the docs in a `Docs:` commit, and `polix:verifier` checks the whole plan, with up
  to five iterations of its own, committed as `Final:`. It never pushes.
- `/polix:build` needs a clean working tree: with changes other than the plan and the task file it comes from, it
  stops and asks to commit or stash them, unless it resumes a plan `in-progress` or `blocked`. A task that does not
  close leaves the plan `blocked`, its changes uncommitted and no later task built; once a person clears it, the
  build resumes it with those changes. `Pre-existing` leaves the prompts of `polix:verifier` and `polix:reviewer`.
- `polix:builder` builds one task per launch (`Task:` replaces `From:`), and an iteration of the plan names its
  `task`, or `final`, instead of a list of `tasks`; a failed commit is a finding with `source: commit`.
- `/polix:plan` sizes a task to one behaviour that its own tests show, without the guide of about 400 lines, and
  `polix:critic` reports a task that mixes behaviours or cannot be verified apart.

- Only `polix:builder` and the hooks of the project run the tests, linters and builds of a build.
  `polix:verifier` runs only the `verify` of the criteria it evaluates, for a task and for `final`, and never the
  `verification` of the plan. `polix:reviewer` only reads the change, in plan mode and in change mode: it runs
  nothing but `git` (no `polix rules check`, tests, linters, builds nor probes in a temporary folder), judges the rules
  by reading them, and its report and the report of `/polix:review` lose `Checks`. `polix:builder` runs the
  `verification` once after its baseline instead of twice. `/polix:plan` and `polix:critic` require each `run` of a
  `verify` to run only the tests of its criterion, never the whole suite, a linter nor a build. No agent runs
  `polix rules check --changed` any more: a repository that wants it puts it in its hooks.

- The skills and agents of the plugin work in any project: only `/polix:doctor`, `/polix:risk` and
  `/polix:workflow` name polix, which a new test of the package `plugins` enforces. The others take the folders of
  plans, rules, reports and tasks from `AGENTS.md`, `CLAUDE.md` or the session, `ai/` by default, and the base
  branch from `AGENTS.md`, `CLAUDE.md` or the default branch of `origin`, else `main`, instead of `polix.yaml`.
  They name each other without the prefix of the plugin, so the `agents` of a new plan name `builder`, `verifier`
  and `reviewer`; `/polix:build` takes both forms. The skills pass the folder of rules to `polix:builder`,
  `polix:reviewer` and `polix:auditor` in a new `Rules:` line of their prompt. Their descriptions say they run
  when the user or the workflow of the project asks for them.
- `/polix:add-rule` no longer needs polix: it parses the files it writes and runs each new `check` as `AGENTS.md`
  runs the checks of the rules. `/polix:init` keeps the sections of the current `AGENTS.md` outside its template that
  the user confirms, not only `## polix`, and no longer lists `polix.yaml` as a fixed item of `Layout`.
- Fixed inconsistencies of the plugin: the plan skill no longer forbids naming the subagents of its own `agents`;
  `polix:builder` reads `branch` from the plan, not from a frontmatter it no longer has, and the instances of a
  finding from its `problem`, which `/polix:build` now fills with them; the report of `/polix:review` keeps the
  `Instances` of `polix:reviewer` and the one of `/polix:audit` the `Impact` of `polix:auditor`; `/polix:build`
  never edits the folder of tasks when it updates the docs; `/polix:workflow` no longer names the removed
  `polix:rules-reviewer`.
- The help of `polix install`, `examples/AGENTS-polix.md` and the recipe of `docs/use-cases.md` that keeps the
  subagents away from the workflow no longer name the removed agents `polix:workflow-author`, `polix:rules-author`
  and `polix:rules-reviewer`; the fragment names `polix:verifier`, which it lacked.

- `polix:builder` runs, and needs passing for `done`, only the `verify` of the criteria whose last covering task it
  is, as the verifier evaluates them: a task that shares a criterion with a later one no longer ends `departed`.
- The limits of `/polix:build`, five iterations and two that fix nothing, count only the iterations of the run, so
  a resumed plan gets them again.
- `/polix:build` runs `polix:reviewer` with `Task: final` next to `polix:verifier` after each iteration of the
  final verification, so its fixes are reviewed before the `Final:` commit. A plan file git ignores stays out of
  the commits, and with nothing to commit there is no `Final:` commit.
- `polix:verifier` and `polix:reviewer` give each finding a `Repeats:` line, which `/polix:build` copies into
  `repeats` instead of judging it, and `polix:verifier` gets the `Skipped:` line `polix:reviewer` already had.
- `polix:reviewer` requests changes for a `major` finding too, as `polix:critic` does and `/polix:build` treats it.
- `/polix:plan` follows `critic.md` itself, in a pass of its own, when the agent `critic` is missing, as in Codex,
  and says the critique is not independent, instead of stopping.
- `/polix:add-rule` removes the rules it migrates from `AGENTS.md` or `CLAUDE.md` too, after its confirmation,
  and lists them in `Pending` when the edit is denied. Its `paths` is `**/rules/*.yaml`, so a `path` other than
  `ai` no longer hides it from the model.
- The descriptions of `/polix:init`, `/polix:doctor`, `/polix:risk`, `/polix:task`, `/polix:plan`, `/polix:build`,
  `/polix:review` and `/polix:audit`, which the model cannot invoke, say they run only when the user asks for them.
- `/polix:doctor` explains the areas `binary`, `git`, `repo`, `githooks`, `memory` and `requirements` of
  `polix doctor`.

### Removed

- The field `fails_first` of the `new` tests of a task in the plan: the builder no longer reads it, and a plan
  written before keeps it without effect.
- Plans in Markdown: `/polix:build` and `/polix:plan` no longer build nor adjust them and offer to write a new YAML
  plan instead; `template.md` of `plan` and the sections `Markdown plans` of `polix:builder` and `polix:verifier`
  are gone.

### Fixed

- `/polix:risk` finds the fix and revert commits within its sample, and on macOS: `-n` with `--grep` took the last
  200 matching commits of the whole history, and `\b`, which `git log -E` lacks, matched nothing.
- Inconsistencies of the plugin: the tests of a refactor in `/polix:plan`, the place of the plan of a task in its
  `Input`, its questions, the size in `risk_and_size` instead of a count of tasks, the base of `stats.code`, the
  examples of `journeys.md` that ran a whole suite or named the differential as a command, the category of the
  example finding of `/polix:build`, and the templates of `writing-skills` and `writing-agents`, which used the
  phrases the tests of the plugin forbid.
- `/polix:build` writes the departures of `polix:builder` and the failures of its baseline in the `evidence` of the
  plan, as lines `Departure:` and `Baseline:`. `polix:verifier` and `polix:reviewer` no longer report a departure
  the plan records as a finding, and the builder of an iteration, which takes no baseline, no longer counts a
  failure that was already there as its own.
- `polix:verifier` and `polix:reviewer` leave out the task file of the plan, which `/polix:build` commits with the
  first task, instead of reporting it as part of the change. `polix:verifier` builds the program a `verify` runs
  into a temporary folder, which its limits forbade while they asked for builds outside the repository.
- `polix:critic` no longer asks a plan already built for an empty `iterations`, and reports nothing on its tasks
  `done`, which `/polix:plan` never rewrites. `/polix:plan` points its steps to `Adjusting a plan`.
- `/polix:risk` measures the sample into a folder of `mktemp -d`: `$TMPDIR`, often unset on Linux, wrote to `/`.

## [0.12.1] - 2026-11-20

### Changed

- The agent `polix:critic` runs on `opus` with effort `high` instead of `fable` with effort `medium`.

## [0.12.0] - 2026-11-18

### Added

- The skill `/polix:grill-me` interviews the user one question at a time about a plan, a decision or an idea until
  both share one understanding: it maps the decisions as a tree, asks alone the decision whose prerequisites are
  settled that unblocks the most, with `AskUserQuestion` (its number and progress in the header, two to four
  alternatives with the pros and cons of each in their description, the recommended one first) or as text without
  it, as in Codex, finds the facts itself with the agent `Explore` without holding the question for them, and acts on
  nothing until the user confirms the summary, also with `AskUserQuestion`. Adapted from the skill `grilling` of
  mattpocock/skills.
- The agent `polix:critic` reviews a plan of `/polix:plan` before its approval, in a context of its own and reading
  only the plan: every fact the executor needs defined, no two places of the plan in contradiction, and every edge
  case studied. It walks the tasks as the executor would, never edits a file and returns a verdict with findings
  `blocking`, `major` or `minor`, runs on `fable` with effort `medium`, and joins the agents `polix install --skills`
  lists.
- `polix install` turns the auto memory of Claude Code off with its hooks: whenever it writes the hooks of Claude
  Code into a repository, it also sets `"autoMemoryEnabled": false` in the same `.claude/settings.json`, in the same
  write, so the notes the agent saves by itself in one session never steer the next ones away from the workflow and
  the rules of polix. It writes `false` whatever value the key had, in its place when the file has it and as the last
  key otherwise, and leaves a file that already holds it and the current hooks as it is; there is no flag to keep the
  auto memory on. The summary to confirm names the file `with auto memory off`, and the report adds `Auto memory of
  Claude Code is off in <file>, so every session follows the rules of polix.` after the hooks registered. Only the
  committed project settings get it: never the local settings, the settings of the user nor the hooks file of
  Codex. `examples/claude-settings.json` ends with the key.
- `polix doctor` has a new area `memory`, in a repository whose settings of Claude Code register polix: `auto memory
  of Claude Code is off`, or a warning naming what turns it on, decided as Claude Code does, the first that sets it
  wins: the variable `CLAUDE_CODE_DISABLE_AUTO_MEMORY` (`1` off, `0` on), then the local settings, the project ones
  and the ones of the user. The warning never fails the doctor, so `polix doctor --hook` still exits 0.

### Changed

- A `polix update` run by a person, whose refresh rewrites the hooks of polix in the repository of the working
  directory when its settings register them, also sets `"autoMemoryEnabled": false` there, so the repositories polix
  already governs get it without a new install; settings that do not register polix are not touched, and the session
  start hook still writes no file of a repository.
- `polix uninstall` leaves `"autoMemoryEnabled"` when it removes the hooks of polix, since it cannot tell whether
  install or the team wrote it, so a settings file left with only that key stays.

- `/polix:plan` interviews the user as `/polix:grill-me` does: one design tree for the whole plan, where every
  decision of the approach and the tasks hangs off the outcome, and one decision per call of `AskUserQuestion` (its
  number and `n of m` in the header, two to four alternatives with their pros and cons, the recommended one first),
  or per message as text without it, as in Codex, instead of rounds of questions grouped by key. A fact only the user
  knows, such as the problem or a threshold, is asked with two to four hypotheses drawn from the request and the
  code. Steps 4 to 6 become one Step 4 that maps the tree, asks the decision of the frontier that unblocks the most
  and writes each answer into its key, so the self-review, the critique, the approval and the report become Steps 5
  to 8. A deferred decision blocks only its branch and is asked again once the frontier is empty; while it stays
  open, the plan is never approved. The findings of `polix:critic` that need a decision are asked one at a time, and
  the approval asks to approve first, saying the result is just above the dialog; an adjustment reopens the
  decisions it touches. The skill still explores the code itself, with at most two `Explore` subagents.
- `/polix:plan` has a new step between its self-review and the approval: it launches `polix:critic`, fixes with
  targeted edits what the plan, the request, the code, a rule or an answer already settles, asks the user the findings
  that need a decision, and launches it again, until no `blocking` nor `major` finding is left or after
  three rounds; what stays open goes to `Pending`, and the approval shows the rounds, the findings fixed, asked and
  left open. Every time the plan goes back to its interview, the self-review and the critique run again. Without the
  agent, the skill stops, and nothing of the review is saved.
- `/polix:plan` never runs in plan mode: started in it, it stops and asks the user to leave it and run the skill
  again; the section `Plan mode`, which wrote the plan as a draft for `ExitPlanMode`, is gone.

## [0.11.0] - 2026-11-15

### Changed

- A YAML plan groups the figures of its build under `stats`: `start`, `end`, `duration` and `tokens` move from its
  root into it, with the same values and formats. /polix:plan writes each of them `none`, and /polix:build sets them
  there; a plan written before keeps its values, which the build moves under `stats` when it next runs.
- A YAML plan opens with `version`, `title`, `branch`, `status`, `reference`, `artifacts` and `created`, then the
  blocks `risk`, `stats` and `agents`. `risk` is a map of `level` and `reason`, which replace `risk` and
  `risk_reason`. /polix:plan proposes `agents` from `risk.level`, and moves the two keys of a plan written before
  into `risk` when it adjusts it.

### Added

- Two fields of `stats` of a YAML plan, which /polix:build sets: `iterations`, the runs of the build on the plan, a
  resumed one included, and `code`, the `files` changed and the `lines` added plus removed against `HEAD`, the plan
  left out and the untracked files counted, as the last run measured them. The stats of the build give both.
- A task of /polix:task holds `User stories`, after its summary: one line `As a <role>, I want <capability>, so
  that <benefit>.` per role or capability a `feature` or an `idea` serves, and "none" for any other type. The role
  comes from the request or the user, never invented; the benefit is what the role gains, while the cost and the why
  now stay in `Problem`; `Outcome` names the commands, files and messages; and each story has an item of `Done
  when` that shows it. The skill asks the role and the benefit the request leaves open. Earlier tasks stay valid.
- `guardrails.builtin`, the built-in good practices every repository with a `polix.yaml` gets without writing them:
  a map, written first in `guardrails` by `polix config fmt`, of four switches, each `true` when left out.
  `forbid_commit_no_verify` refuses an agent's `git commit` that skips the hooks of git, in every repository, with
  the items of `forbidden_commands` `git commit*--no-verify*`, `git commit* -n *` and `git commit* -n`, and
  `Never skip the git hooks: fix what they block and commit again.`
  `forbid_git_destructive_commands` refuses a forced `git push`, `git reset --hard` and a forced `git clean` with the
  items `git push*--force*`, `git push* -f*`, `git reset*--hard*`, `git clean* -f*` and `git clean*--force*`, each
  with its reason. Both are presets that expand at load into items of `forbidden_commands` before the written ones,
  matched as any item against the text of each command of the line, nested ones included, so a commit message that
  cites `--no-verify` is refused too while `echo "git push --force"` passes; each refusal is its reason followed by
  the line, logged from `guardrails.builtin.<key>`, and `polix graph` draws each item first in the subgraph
  `guardrails` with that origin. `format_polix_files` runs `polix config fmt` after an edit of the root `polix.yaml` and `polix rules
  fmt` after an edit of a yaml file of the rules folder, before the entries of `format_on_edit`; a written item that
  runs the same command keeps running, and its run is skipped as already passed. `check_polix_files` runs `polix
  config check` on every commit that stages the root `polix.yaml` or a file of the rules folder, the first entry of
  `githooks.pre_commit`. `polix config check` reports a value other than `true` or `false` and an unknown key of
  `builtin` at the line of the key, and a `builtin` that is not a map. A polix older than this reports `builtin` as an
  unknown key of `guardrails`, so set `requires` to a release that has it.
- `also_on_save` in an item of `guardrails.check_on_stop`, `false` when left out and written last by `polix config
  fmt`: with `true` the check also runs on every commit, as an item of `check_on_save` with its `run`, `changed` and
  `message`, after those of `check_on_save` and before the entries written in `githooks.pre_commit`, so a check is
  written once for both moments; `wait_agents` applies only to its entry on `stop`. Its strings are also checked with
  the vocabulary of `githooks`, and a placeholder git can never give, as `{path}`, is a problem at the line of the
  item, never with the hint of a newer polix.

### Changed

- `polix graph` draws the entries of `githooks`, written or expanded from `builtin.check_polix_files`,
  `check_on_save` and `also_on_save`, in a subgraph `githooks.<event>` after the events of `on`.
- Every repository with a `polix.yaml` now gets the hooks of git installed on every session start, since
  `check_polix_files` gives it gates of git: on a git older than 2.54 the agent is told on every start that they are
  not installed, until the repository sets `guardrails.builtin.check_polix_files: false`. Every repository also gets
  the forced `git push`, `git reset --hard`, forced `git clean` and `git commit --no-verify` of the agent refused;
  set the key of each one to `false` to keep the old behaviour.
- The top-level key `max_stop_retries` is now `stop_retries`, and its default drops from 3 to 1: a failing gate of
  `stop` or `subagent_stop` blocks once on the same content before the loop guard lets the agent stop. A
  `polix.yaml` that writes `max_stop_retries` stops validating, reported as `unknown key "max_stop_retries": use
  stop_retries`, never with the hint of a newer polix, and `max_stop_blocks` now hints `use stop_retries` too; rename
  it, and set `stop_retries: 3` to keep the old limit. A negative value is reported as `stop_retries must be positive`.
- This repository's `polix.yaml` drops `max_stop_retries`, the format items of `polix.yaml` and the rules and the
  `polix config check` item of `check_on_save`, which the defaults replace.

### Known limits

- The built-in blocks do not cover other ways to skip the hooks of git, as `git -c core.hooksPath=... commit`, nor
  the `--no-verify` of `git merge`, `git am` and `git push`, nor a push refspec that starts with `+`.
- Being globs over the text of a command, they let through the forms their patterns do not match, as `git commit
  -nm x`, `git clean -xfd`, an abbreviation of a long option and git run by another name or path (`git.exe`), and
  refuse a commit message that cites `--no-verify` or a word `-n`.

## [0.10.0] - 2026-11-15

### Added

- A YAML plan holds `agents` at its root: a list with the `name`, `model` and `effort` of polix:builder,
  polix:verifier and polix:reviewer. /polix:plan proposes them from the risk of the plan (low: sonnet and high,
  haiku and medium, sonnet and high; medium: opus and high, sonnet and high, opus and xhigh; high: opus and high,
  sonnet and xhigh, opus and max), shows them for approval so the user may change them, and proposes them again
  only when the risk changes; /polix:build launches each subagent with its item, `inherit`, a missing item or a plan
  without `agents` leaving it to the frontmatter of the agent, and gives them in its stats.
- Three lifecycle shortcuts of `guardrails`, so the basic runs of each moment of the work need no entry of `on` nor
  of `githooks`. `exec_on_start`, a list of `run` and `message`, runs each command on every session start (startup,
  resume, clear and compaction) as an entry of `start` with `always`, after the install of the hooks of git; a
  failure only reaches the AI. `format_on_save`, a list of `run`, `changed` and `message`, runs each command right
  before a command line of the agent that stages files (`git add` or `git stage`, also next to a `git commit`) when
  an uncommitted file matches its `changed`, as an entry of `pre_command`; a failure blocks the line.
  `check_on_save`, a list of `run`, `changed` and `message`, runs each command on every commit, whoever makes it, as
  an entry of `githooks.pre_commit` before those written there, with the vocabulary of `githooks` and its `changed`
  on the staged files; a failure aborts the commit with the message and the line of the failed command, its problems
  name `guardrails.check_on_save` at the line of the item, a placeholder git can never give its hooks (`{path}`,
  `{command}`, `{commit}`, `{subject}`) or `wait_agents` there never with the hint of a newer polix, and an item
  alone makes every session start install the hooks of git. A polix older than this reports them as unknown keys of
  `guardrails`, so set `requires` to a release that has them.

### Changed

- `guardrails.run_on_stop` is renamed `check_on_stop`, with the same keys and behaviour; only its wait notice now
  reads `check_on_stop waits for the subagents still running: ...`. `run_on_stop` is rejected as an unknown key of
  `guardrails` with the hint `use check_on_stop`, never with the hint of a newer polix: rename it in every
  `polix.yaml` when you update polix, or its agent is blocked until then.
- `polix config fmt` writes `guardrails` in a fixed order: first the protections, `protected_files`,
  `protected_branches` and `forbidden_commands`, then the lifecycle shortcuts in the order the work reaches them,
  `exec_on_start`, `format_on_edit`, `format_on_save`, `check_on_stop` and `check_on_save`. An existing file moves
  `protected_branches` before `forbidden_commands`.
- The start context says exactly how to stage and commit so polix sees it: stage with `git add <paths>` or
  `git stage`, never `git commit -a`, `-am`, `--all` nor paths after `git commit`; run `git commit` by its name,
  never through a git alias, a variable, a script or a wrapper such as `timeout`; end the line with the commit or
  follow it only with `&&`, since after `;` or `|` polix cannot tell whether it succeeded; and pass the message with
  `-m`, `-F` or a heredoc inside `-m`. It no longer forbids chaining a commit with `&&` nor wrapping it in `bash -c`,
  which polix recognises, and a test pins every form the rules allow or warn about against the recognition of
  commands.

### Fixed

- A value of `guardrails` written as a YAML alias (`run: *lint`, an argument of a run list as in
  `run: [*bin, run, ./...]`, `changed: *go`, an item `- *push` or a whole shortcut) reads as the value of its anchor, as in the entries of `on`, instead of failing as a value of another
  form; so `check_on_save` can reuse the commands and globs anchored in `check_on_stop`, which comes before it. An
  item read through an alias, among the strings of `protected_files` or `protected_branches` too, is reported at the
  line where its shortcut writes it, the alias of the list, even when its items are aliases too, or else of the item, never at its anchor in another shortcut.

## [0.9.0] - 2026-11-15

### Added

- `/polix:build` records the build in four new keys of the root of a YAML plan: `start`, when it first set the plan
  `in-progress`, and `end`, when it last ended it `done` or `blocked`, both taken from the shell with the local
  offset; `duration`, end minus start, interruptions included; and `tokens`, the sum across every run of the usage
  each subagent reports when it returns. The tokens leave out the coordinator's own, which no report gives, and are
  `unknown` when a subagent reports none, as in Codex. The stats of the build give them, with the tokens of the run by
  agent. `/polix:plan` writes them `none`, and a plan in Markdown gets the figures only in the stats.
- The condition `finished_since_commit: <subagent>` (or a list, all of them), which holds while the latest end of the
  subagent in the session was on the commit HEAD points to now, on any branch, whatever changed in the files since: it ignores the
  scope of the entry and never compares the content. A commit, or any move of HEAD to another commit, stops it
  holding until the type ends again, and it never holds without a known HEAD. polix observes the end of the types it
  names as it does for `finished`, with the same line, and `polix config check` reports an empty type, an empty list
  and a value that is not a string nor a list of strings. `finished` keeps its behaviour, but for an empty list or a
  type whose placeholders expand to nothing, which no longer hold on the end of any subagent, and `polix config check`
  reports its empty list too. A polix older than this reports it as an
  unknown condition, so set `requires` to a release that has it.
- The event `post_commit`, which fires after a commit of the agent succeeded, to remind it of the docs or of the Jira
  ticket without getting in the way of the commit: it comes right after the `post_command` of a command line that
  ended with exit code 0 and holds a `git commit` that decides that code, so a failed commit, one that does not decide
  the exit code (`git commit -m x; echo done`) and one in another repository give none. It takes `run`, `inject` and
  `notify`, never blocks (`block` and the condition `exit` are rejected), and every `inject` and `notify` acts on every
  commit, with no `injected` or `notified` line. On it `changed`, the measures and their placeholders look at the
  commit just made, not at the working tree, and when git cannot read it they hold and the call warns. Needs no new
  hook, and a polix older than the event reports it as unknown, so set `requires` to a release that has it.
  `docs/use-cases.md` has a recipe.
- The skill `/polix:task` adds a task to the backlog `ai/tasks/` from a template: a frontmatter with `title`, `type`
  (`feature`, `bug`, `refactor`, `chore`, `docs` or `idea`), `status` (`open`, `planned`, `done` or `dropped`),
  `priority`, `reference`, `plan` and `created`, then `Problem`, `Outcome`, `Done when`, `Scope`, `Context` and
  `Open questions`. It says what and why, never how, and asks in one round only what the request leaves open.
  `/polix:plan <task>` plans from it, gives its path as the `reference` of the plan and sets the task `planned` with
  the path of its `plan`.
- The skills `/polix:writing-skills` and `/polix:writing-agents`, which write or rewrite a skill or a subagent of
  Claude Code in one format: frontmatter, `Requirements`, `Input`, `Output`, `Limits`, a checklist under
  `How to operate` and `References`. `Limits` hold only what applies across the steps (scope, authority, trust and
  evidence) and counters a failure the model shows without it; a constraint of one step goes in that step, and one a
  mechanism already enforces (`tools`, a hook, a check) is not repeated. Both stay open to the model while it works
  on `**/skills/**` or `**/agents/*.md`.
- The field `branch` in the frontmatter of a plan: `/polix:plan` writes the branch it plans on, and `/polix:build`
  switches to it before the first iteration, stopping to ask when the working tree holds other changes or the branch
  does not exist; the builder stops when it runs on another branch. A plan without `branch` builds where it is.
- The placeholders `{commit}` and `{subject}`, the short hash and the subject of the commit just made, on
  `post_commit`, and an empty text on any other event.
- The top-level key `path` of `polix.yaml`, right after `version`: the folder of the AI, relative to the root, `ai` by
  default, which holds `rules/`, `plans/`, `reports/` and `tasks/`. polix reads the rules of `<path>/rules`, and
  `polix config check` rejects a path that is absolute, the root itself, outside the root or a glob. An older polix
  reports `path` as unknown, so set `requires` to a release that knows it.
- The start context names the root of the working tree and the folder of tasks, `tasks/` below `path`, next to those
  of the rules, the plans and the reports.

### Changed

- The agent `polix:reviewer` looks for every way a change breaks what it promises in its first review, so a build
  needs fewer iterations to find variants of one bug. It lists the guarantees of the change (its comments, docs and,
  in a plan, `constraints` and `cross_cutting`) and tries each against hostile cases of its kind of code: paths and
  links, shells, parsing, state, external processes and formats. A second pass hunts the other paths to the root
  cause of each finding, reported as its `Instances`, with a `Fix` that closes the cause rather than the instance,
  and reviews the changed functions the first pass left. `/polix:build` marks as `repeats` a finding that breaks the
  same guarantee by another path and passes those to the reviewer as `Repeats`, whose class it sweeps again.
  `polix:builder` fixes the root cause of a finding with one test case per instance. `/polix:plan` turns each
  guarantee on security or platforms into a criterion with a journey per way it could break.
- The conditions `file`, `contains` and `path` see the files git ignores, and `file` and `contains` the files under
  `.git` too, so a plan kept out of git counts: `file` holds when any file of the working tree matches, tracked,
  untracked or ignored, and `contains` searches the text in those files. A glob with a folder (`ai/plans/*.md`) only
  looks inside it, and one without (`*.js`) walks the whole tree, `node_modules` and `.git` included: give it a
  folder. The entries of `pre_edit` and `post_edit` now fire on the edit of an ignored file inside the repository, a
  plan, a build output or a local `.env`, `format_on_edit` among them, where before they skipped it; an edit outside
  the repository still skips them. To leave ignored files out of an entry, write a `not` with `path`. `changed`, the
  measures, the content hash and the edits a command makes keep git's view and leave ignored files out, and an
  invalid `polix.yaml` still lets ignored edits through. No condition nor key is added.
- `/polix:plan` writes the plan as a YAML file, `<plans>/<name>.yaml`, from the `template.yaml` of the skill, so a
  program can read it. Every collection is a list of objects with named fields, and the journeys, criteria, tasks,
  constraints (`CON-NN`), decisions (`DEC-NN`) and literals open with their `id`. Each fact lives in one place and the
  others name it by its id: each step of a journey is an object, and an exact string is the `literal` (`LIT-NN`) of the
  step that first shows it; a criterion names its journeys in `cujs` instead of restating them; the decisions on the
  outcome and on the approach are one list `decisions`; the overview names its example journey by id; a task lists only
  the paths its behaviour lives in, and the builder finds the callers, fixtures and docs that follow. A task has no
  checks of its own: the builder runs its tests, the `verify` of the criteria it covers and the `verification` of the
  plan. Its `summary` never restates its tests, and the `design` stops at what other modules use, never a private
  helper. The plan holds no derived data: no `tasks` nor `iterations` count, no `Progress` and no checklist of criteria,
  since each task and criterion carries its `status` and `evidence`. The starting point is gone: its files to read were
  the files of the tasks, and the builder takes the `verification` of the plan as its baseline. Prose goes in literal
  blocks `|`, so it needs no quoting. `/polix:build` builds the tasks, then checks them with the verifier and the
  reviewer; when they leave something to fix, it appends an iteration (`ITER-NN`) to `iterations` with the tasks
  still to do and the findings to fix (`FND-NN`, numbered across the plan), and launches the builder on it. The builder
  never edits the plan: it reports the `status` and `evidence` of each task and finding, and `/polix:build`, which
  coordinates the run, writes them in the plan. The reports of the agents keep their format and no longer go into the
  plan. The agents `builder`, `verifier` and `reviewer` read the keys of the plan. A plan in Markdown is still adjusted with
  `template.md` and built in its own format.
- The start context is injected on every `start` of a valid `polix.yaml`, to Claude Code and Codex, with no switch:
  the rules on commits, the root and the four folders below `path`. The skills of the plugin take their folders from
  it, and its agents from `path` of `polix.yaml`.

- The skills and agents of the plugin name the section of their limits `## Limits` instead of `## Rules`, so it is
  not mistaken for the rules of the folder of rules; a test of the package `plugins` keeps it. Each `Limits` keeps
  only what holds across the steps: the procedure and the format of the file written moved to their step or to a
  reference (`Calibration` of `risk`, `Writing entries` of `workflow`, `Plan mode` and `Plan file` of `plan`, Step 3
  of `init`, Step 4 of `builder`, `Check runner` of `rules-author`), with no change of behaviour.
- A variable of `vars` can no longer be named `commit` or `subject`, which are now built-in placeholders like `path`
  and `branch`: `polix config check` reports it, so rename the variable before updating.

- `/polix:plan` plans by outcome: the plan has three level-2 sections, `Overview` (with `Problem`, `Affected`, `Context`
  and `Terms`, the terms a new reader would not know), `Specification` and `Approach`, then `Iterations`.
  `Specification` holds the `Outcome`, the result expected as its users see it with its `Interface` and its `Journeys`,
  the `Scope` (`In scope`, the areas it touches, and `Out of scope`), the `Constraints`, the `Acceptance criteria` and
  the `Decisions` on the outcome. `Approach` holds the technical design behind that interface, with the path of each
  journey through the components and the cross-cutting concerns (observability, security, privacy, existing data and
  rollback), the technical decisions in the manner of an ADR (source, discarded alternatives and consequence), the
  risks, the starting point, the verification, `Progress` and the tasks, now `#### Task N`. It explores the code itself
  with `rg` and targeted reads while it runs the tests once, and delegates to at most two `Explore` subagents of
  Claude Code, on `haiku` with breadth "medium", only a sweep that would flood its context: subagents on the model of
  the session cost several times the rest of the plan and repeated reads the skill makes anyway. After settling the
  problem and the split, the skill writes the plan in two parts: it drafts `Overview` and `Specification`, asks the user
  what they lack in rounds, the questions that change the most first, and writes them; then it does the same with
  `Approach`, asking the approach first, once the outcome settles what it must build. The report after the approval
  gives the path, the status, the delegated decisions and what is pending, without repeating the outcome the approval
  showed. Every journey is checked by a criterion. The section `Request`
  is gone: every requirement of the user goes to `Outcome`, which the review checks the work against. A contract
  consumed outside the repository changes by expand-contract. The section `Missing docs` leaves the plan for the report.
  The plan also reads for a human reviewer: `Overview` is a summary of about ten lines in plain language, with what
  changes, what not, the risk and size, and one minimal example; each fact is said once, in the section that owns it;
  the files, tests and changes of a task are nested lists; every requirement reads alone and every `Verify:` names the
  tests that prove its criterion; the English prefers the possessive to chains of "of"; and blank lines separate the
  paragraphs, of at most three sentences, while lists stay tight. Each task is prose
  for the reviewer, what it delivers and how, how its tests prove it and its high risk, then a `yaml` block with its
  data for the executor: `covers`, `files` (under `create` and `modify`, each with what changes), `tests` (by test
  file, `new` and `kept`), `rules`, `reuse`, `verification` and `differential`; `Changes:` is gone into `files`. The
  builder, the reviewer and `/polix:build` read that block, and still read the bullets of a plan of the earlier format.
  A bullet that opens with a label writes it in bold, such as `- **Given:**` or `- **Source:**`.
- The properties of a plan move to a YAML frontmatter: `title`, `status`, `risk`, `risk_reason`, `reference`,
  `artifacts`, `created`, `tasks` and `iterations`, which the build counts; the body still opens with the `#` title.
  `artifacts` lists the external resources of the change, such as an artifact of Claude Design, a prototype or a
  document. `status` takes `planned`, `approved`,
  `in-progress`, `blocked` and `done`. `/polix:plan` ends by showing the user the outcome of the plan, its scope and its
  acceptance criteria, and sets `approved` once the user approves it; `/polix:build` refuses a plan still `planned`,
  sets `in-progress` while it runs and ends it `done` or `blocked`, where it used `building`, `built` and `partial`. A
  plan of the earlier format, with a `- Status:` header, keeps its values and needs no approval.
- The `Journeys` of `Outcome` are critical user journeys, `##### CUJ-01`, each with `Given:`, `When:` and `Then:`, and
  `And:` and `But:` when they need more steps. A step may carry a block of literal data, the request, body or output of
  the contract, saying whether it is exact or partial; it is the only block a plan allows. A change with no visible
  effect, such as a refactor, gives the structure after it in the `Interface` of `Outcome`, and journeys `(kept)` and
  criteria of the existing behaviour, verified against the base version. The acceptance criteria are a checklist, `- [ ]
  AC-01: <title>`, with one block each: its `Requirement:` in one EARS sentence (Easy Approach to Requirements Syntax),
  the journeys it checks and how to verify it. A non-functional requirement is a criterion of its own, with a measurable
  threshold and no journeys. `/polix:build` marks each line `[x]` when met or `[-]` with why. Plans of the earlier
  format build and review as before.
- `/polix:build` runs a plan unattended: it asks only before it starts, and never during the run, nor about the changes
  made before it, which it notes and the reviewer leaves out. It coordinates and never builds: each iteration launches
  `polix:builder` on what is open, the tasks `[ ]` or `[-]` first, which it tries again another way from their
  departure, else the findings; then `polix:verifier` and `polix:reviewer` in parallel. Their reports go into the plan,
  under `### Iteration N` of `## Iterations`, with a result of what the iteration closed and what is still open, and
  the frontmatter counts them in `iterations`. The run files `<plan>.iterNN.md` and `<plan>.revNN.md` are gone. The run
  ends `done` when nothing is open, or `blocked` when two iterations in a row close nothing, after ten iterations, or
  when only tasks a person must unblock are left; the builder marks those `Blocked:` instead of `Departure:`, and the
  report lists each blocker with what to do, and the stats of the build: iterations, tasks, criteria, findings found and
  fixed, agents run and lines changed.
- A new agent, `polix:verifier`, checks a built change against its plan: the outcome and its journeys, that the diff
  backs every task marked done, the acceptance criteria (running each `Verify:` and the plan's verification), the
  scope and the decisions, and the docs. `polix:reviewer` now judges only the code's quality: design, architecture and
  rules, unnecessary abstractions, readability, bugs, security, compatibility and tests; its category `intent` is
  gone. `/polix:build` marks the criteria from the last verification instead of checking them itself.
  `/polix:review`, which has no plan, reviews only the code and no longer takes an intent. The builder works test
  first and marks a task done only when its tests, its verification and the plan's whole verification, architecture
  tests and linters included, pass.
- The state of polix is split into one file per session of the agent, `<git-dir>/polix/sessions/<name>.jsonl`,
  with the lines of its subagents: the name is the session id as it is when made only of `A-Z`, `a-z`, `0-9`, `.`,
  `_` and `-`, at most 128 characters long and not only dots, else its lowercase hex sha256. A hook reads only the
  file of its session instead of the whole log of the repository.
- `finished` and the repeat of a `run` count only within the session: a review that finished, or a check that
  passed, in another session no longer holds nor spares the check, even on the same branch and content, so a new
  session runs its checks and asks for its reviews again. Resume the session (`claude --resume`) to keep them.
- An event without a session id writes nothing and reads no state: it acts as when the log cannot be read, with the
  same warning.
- The single `<git-dir>/polix/log.jsonl` of earlier releases is ignored, by the hook and by `polix log`, and left on
  disk: remove it by hand when its history is no longer wanted.
- `polix log` prints the log grouped by session, each whole under `== session <id> ==`, the most recently active
  last. `-n` (`--tail`) now counts sessions, 5 by default and all of them with `0`, and `--json` prints only the
  lines of those sessions, without headers.

### Removed

- The keys `rules.path`, `plans`, `reports` and `guidance` of `polix.yaml`: a file that keeps one is invalid until it
  is migrated, and `polix config check` reports each one with its hint, never as an option of a newer polix.
  `rules: { path: docs/ai/rules }` becomes `path: docs/ai`, the folder that holds `rules/`; `plans` and `reports` go,
  their folders being `plans/` and `reports/` below `path`; `guidance` goes, the start context being always injected.
- The lines of the start context that asked to change files only with the edit tool of the agent: a repository that
  wants them writes an `inject` on `start`.

## [0.8.1] - 2026-11-12

### Fixed

- A command pattern, of `forbidden_commands` and of the condition `command`, now reaches every line of a command:
  `*` and `?` match a line break too. A pattern such as `git commit*Co-Authored-By: Claude*` missed the message of a
  commit written over several lines, in quotes or in a here-document, the way agents write it.
- `/polix:build` no longer goes on to the docs and the review with tasks the builder never started: when the agent
  `polix:builder` returns with lines `[ ]` in `Progress`, the build launches it again from the first one, up to three
  times while each run marks a task, and a run resumed after an interruption does the same. The builder ends its turn
  only once every task is `[x]` or `[-]`, rereading `Progress` before the verification of the plan. A plan left
  `partial` builds again without adjusting it with `/polix:plan`.
- The context of the missing programs of `requirements` no longer asks the AI to install them: it now asks it to
  tell the user which ones are missing and propose the commands that would install them, installing nothing without
  the user's approval. An agent with broad permissions installed them on its own at the start of a session.

## [0.8.0] - 2026-11-12

### Changed

- The skills `/polix:plan`, `/polix:build`, `/polix:review` and `/polix:audit` carry `disable-model-invocation:
  true`: only the user runs them, typing the command, and the model no longer launches them on its own nor at a
  message of polix, which now makes it ask the user to run them. A gate the model must satisfy alone asks for the
  agent `polix:reviewer` instead. Their description says what each one does, as the menu of commands shows it.
- `polix config fmt` and `polix rules fmt` format files with YAML anchors and aliases on values, instead of refusing
  them, and keep each `&name` and `*name` where it is written: an anchored block collection has its anchor alone at
  the end of the line of its key or of its dash (`run: &test`, `- &fmt`), with its content below. They still refuse,
  each with its own message, an anchor or alias in front of a key (`- &fmt when:` anchors the word `when`, not the
  entry), an anchor on the whole document, an anchor name defined twice and a merge key (`<<`) that uses an anchor or
  alias. A file whose canonical order of keys would put an alias above its anchor is refused with
  `line <n>: the alias *<name> would come before its anchor &<name>: move the anchor up`, and nothing is written.
- `polix doctor` names the git version githooks need in its `ok` line too, `git runs polix githook on pre-commit,
  commit-msg (githooks need git 2.54 or later)`, not only in the warning for an older git.
- polix reads every command line of the agent with a bash parser (`mvdan.cc/sh`) instead of its own heuristics:
  the `command`, `writes` and `exit` conditions, `guardrails.protected_files`, `guardrails.forbidden_commands`, the
  recognition of a commit, the commands allowed with an invalid `polix.yaml` and the commits of another repository
  all decide on the parsed commands. A line the parser rejects, such as a PowerShell one, is read as before.
- The commands nested in `bash -c '...'`, `sh -c`, `$(...)`, backticks, subshells, `if`, `for`, `case`, functions,
  `eval` with literal words and here-documents given to a shell (`bash <<EOF`, `cat <<'EOF' | bash`) now count: `bash -c 'rm -rf /'` meets `forbidden_commands` and
  `bash -c 'rm AGENTS.md'` meets `protected_files`.
- A pattern of `command` and of `forbidden_commands` matches a command as written or normalized, without
  assignments, the wrappers `sudo`, `env`, `command`, `nohup`, `time`, `exec`, `xargs` and `nice`, and the global
  options of git: `command: "git add*"` holds for `git -C x add .`, and `rm -rf*` denies `sudo rm -rf /`.
- The protection of the state of polix reads the parsed line on top of its text: reading the log with a
  redirection into the null device (`cat .git/polix/log.jsonl 2>/dev/null`) is no longer refused, and a line with
  one of the shells or interpreters polix knows (`bash`, `pwsh`, `eval`, `source`, `awk`, `perl`, `python3.12`...,
  without case) or a program whose name is not literal (`$SHELL -c`) is refused too, even with no writer nor `>` in
  its text.
- A commit is recognised only when a `git commit` runs: the text of one inside quotes, as in an `echo`, no longer
  triggers `pre_commit`. Neither does a commit behind a wrapper polix does not know or a wrapper option that takes a
  value (`timeout 60 git commit`, `nice -n 10 git commit`, `sudo -u x git commit`), which the former regular
  expression caught.

## [0.7.0] - 2026-11-12

### Added

- The section `githooks` of `polix.yaml` holds the gates git itself runs on every commit, whoever makes it (a person,
  an IDE or an agent), apart from the events of the AI: `pre_commit`, before the commit is made, and `commit_msg`,
  once its message is written. Its entries keep the shape of those of `on` with a vocabulary of their own: the verbs
  `block` and `run` (a command and a `message`, run on every commit with its output in the terminal: githooks keep
  no log), the conditions `branch`, `changed` (the files staged for the commit) and, in `commit_msg`, `message` (a
  regular expression, or a list, of the first line of the message, without the comment lines of git nor what
  follows the scissors line), and the placeholders `{branch}`, `{message}` and the variables of `vars`. So a team can
  demand a message format by branch, such as the key of the ticket, or by the files a commit holds, and run a command
  that blocks the commit. `polix config check` reports any other event, verb, key, condition or placeholder at the
  line of its entry, and `polix config fmt` writes `githooks` after `on`. `on.pre_commit` does not change and never
  evaluates `githooks`.
- `polix githook <pre-commit|commit-msg> [file]`, hidden, the command git runs: it exits with 1 to abort the commit,
  with each line of its reasons on stderr prefixed `polix: `. Without `polix.yaml`, without entries for the event or
  outside a repository it lets the commit go; a `polix.yaml` that cannot be used aborts every commit with its
  problems.
- `polix install` writes `hook.polix-pre-commit` and `hook.polix-commit-msg` (`polix githook pre-commit` and
  `polix githook commit-msg`) into the local git configuration of the repository, also without `githooks` in
  `polix.yaml`, and warns when git does not list them: git 2.54 or later runs the hooks of its configuration.
  `polix uninstall` removes them, and `polix doctor` warns, never fails, when git does not run them.
- `polix install --githooks` writes only those two hooks of git: no plugin, no hooks of the agents and no
  marketplace. It never asks for confirmation and prints only what changed, nothing when the hooks are already
  there; when git does not list them it keeps them, warns on stderr and exits with 1. Alone with `--agent`, or
  outside a repository, it is an error that writes nothing.
- A hook of git disabled with `hook.polix-<event>.enabled=false`, which git lists as disabled, is not taken for one
  git cannot run: `polix install` (also `--githooks`, which exits with 0) warns that it is disabled in the git
  configuration and leaves it so, and `polix doctor` says the same instead of asking to run `polix install`.
- The summary `polix install` and `polix uninstall` ask to confirm names the hooks of git they write or remove in
  the local git configuration of the repository.
- Declaring `githooks` is enough to get their hooks: a `polix.yaml` with at least one entry in `githooks` expands
  into one more entry first in `start`, from `githooks`, that runs `polix install --githooks` with `always: true`,
  so every session start of the AI puts the hooks of git back, and when git is too old to run them the message
  "The hooks of git of githooks are not installed, so the gates of githooks do not apply to the commits:" reaches
  the AI. `polix graph` draws it as `from githooks`, `polix config fmt` never writes it, and removing the entries of
  `githooks` turns it off.

### Changed

- The plugin spends its effort where a mistake multiplies or nothing else checks the work: `plan`, `reviewer`,
  `auditor` and `init` keep `high`; `builder`, `rules-reviewer`, `audit` and `risk` drop to `medium`, since tests,
  the checks of the rules or the measures of `polix risk` verify them; `build`, `review` and `doctor` drop to `low`,
  since they only launch agents, relay verdicts or follow `polix doctor`.
- `rules-reviewer`, `doctor`, `build`, `review` and `audit` run on `sonnet` instead of the model of the session,
  since they check a list or orchestrate; `plan`, `reviewer`, `auditor` and the rest still inherit it.
- `polix install` and `polix uninstall` take one flag per part, which combine, and every part without any:
  `--skills` (the plugin of the user, with its skills and agents), `--hooks` (the hooks of the agents of the
  repository, which could not be installed alone before) and `--githooks` (the hooks of git of the repository).
  `--skills` replaces `--user`: `polix uninstall --user` is gone, and `polix install --user` stays hidden as
  `--skills`, since `polix update` and the installers run it on the binary they install, which may be a release
  without `--skills`. `--hooks` or `--githooks` outside a git repository is an error; `polix uninstall
  --githooks` removes the hooks of git also when an agent stays.

## [0.6.1] - 2026-11-11

### Changed

- A failing `run` whose output is longer than the 15 lines its answer keeps says so in the line of the command, as
  `just test failed: exit status 1 (last 15 of 412 lines)`, so the AI knows it sees a part and can run the command
  to read the rest. The docs now name that line, `<command> failed: <error>`, in what a failure answers.

## [0.6.0] - 2026-11-11

### Changed

- `polix config fmt` writes the keys of the long form of `run` as `command` (or `rules`), `message` and `always`,
  so the command reads first and the flag last; `always` still goes first in `inject` and `notify`.
- `polix config fmt` separates two entries of an event of `on`, and two items of `forbidden_commands`,
  `format_on_edit` and `run_on_stop`, with one blank line, above the comments of the later one. Two items written on
  one line each, without comments above or below them (a comment at the end of the line is allowed), stay together,
  as a list of patterns does; the lists of texts and the lists
  inside an entry are not spaced, and the blank lines of the source are kept. A `polix.yaml` formatted with 0.5.0
  fails `polix config fmt --check` until it is formatted again.
- `polix rules fmt` keeps together two rules written in flow style on one line each, without comments above or
  below them, as the layout it shares with `polix config fmt` does; any other two rules keep one blank line between
  them.
- The skill `workflow` always keeps in `format_on_edit` the items that run `polix config fmt` on `polix.yaml` and
  `polix rules fmt` on the rules files, and adds them to a new `polix.yaml`; `examples/polix.yaml` carries them.

## [0.5.0] - 2026-11-11

### Added

- The skill `/polix:risk` calibrates `risk.weights` and the thresholds `changed_lines`, `changed_files` and
  `risk_score` of the entries of `polix.yaml` on the history of commits: it measures a sample with
  `polix risk --commit`, weighs the paths by their fix and revert commits, picks the thresholds that make each gate
  hold on the share of commits the user accepts to review (15% by default) and shows the commits that change side
  before writing. Only the user runs it, typing the command.
- `polix rules fmt [--check]` formats every `*.yaml` of the folder of rules (`rules.path`, `ai/rules` by default)
  in place, `retired.yaml` included, with the layout of `polix config fmt`: `rules` first, the keys of each rule in
  the order `id`, `description`, `scope`, `deterministic`, `check`, `reason` and then any other, the rules in their
  order, and exactly one blank line between two rules, above the comments of the later one. It is all or nothing:
  when a file cannot be formatted, an id is repeated (retired ones included) or a file does not decode as rules, so
  no repeat can be ruled out, it reports it and writes no file. With `--check` it writes nothing and exits with 1
  naming each file that is not formatted. A missing folder, or one without `*.yaml`, has nothing to format.
  A `polix.yaml` that cannot be read or parsed, requires a newer polix or has a `rules.path` that cannot be a folder
  stops it before any file is read.

### Changed

- The switches `edit` and `layout` of `guidance` are off by default: a `polix.yaml` that leaves them out no longer
  injects the instructions on edits nor the folders of the AI on `start`; `true` turns each one on. `commit` stays on
  by default.
- An id repeated among the rules is found by the loader of the rules, so `polix rules check` stops on it too, before
  running any check, with `<file> <id>: id repeated, also in <other file>`; an invalid rule of any file still wins.
  The id of a rule of `retired.yaml` counts as taken: an active rule with it is an id repeated, naming
  `retired.yaml`, in `polix rules check`, `polix config check` and `polix doctor`. Repeats among the retired rules
  are not reported, and a `retired.yaml` that is missing, cannot be read or is not YAML changes nothing. A repository
  that carries such an id today fails `polix rules check` after the update.

### Fixed

- The loop guard bounds the blocks of `stop` and `subagent_stop` after a `run` whose command writes files the tree
  does not ignore, as a coverage report or a build output, whether that `run` fails itself or a later entry blocks:
  every run left a new content hash, so the blocks never met on one and the agent was kept from stopping forever,
  above all with a `run_on_stop` item without `changed`, which runs on every stop. The `blocked` line of such a stop
  now carries `before`, the content hash the stop started from, and the guard chains the blocks through it while the
  agent changes nothing, letting the agent stop after `max_stop_retries` blocks; an edit of the agent breaks the
  chain. The warning of a stop let through names `max_stop_retries`.

## [0.4.0] - 2026-11-11

### Added

- The condition `agents_are_running: true|false` tells whether subagents of the session, of any type, are still
  running, the one that acts aside, on every event: a commit, an edit or the end of a turn can wait until every
  subagent has ended. polix writes to its log when each subagent starts and ends, with the `agent_id` of the
  subagent, so two of one type are told apart, and the `source` of a session start as the key of its `started`
  line. On each `stop` and `subagent_stop` of Claude Code that carries `background_tasks`, polix corrects the log
  with it: a subagent missing from the list, as an interrupted one, gets an `ended` line and no longer counts. A new
  session, a resume or a clear closes every subagent left open; a compaction does not. Codex sends no such list, so
  it counts by the log alone. `polix config check` reports a value that is not `true` or `false`.

### Changed

- The items of `guardrails.run_on_stop` wait for the subagents still running by default: while a subagent of the
  session runs, their checks are skipped, every stop that holds one back tells the user `run_on_stop waits for the
  subagents still running: its checks run on the next stop after they end.`, and they run on the next stop after
  the subagents end. `wait_agents: false` keeps an item running as before. A workflow with `run_on_stop` now writes
  the start and the end of every subagent to its log.

- The skill plan writes plans for one executor that runs every task in order, in one go: tasks have no
  `Depends on:` and may share files. A plan is written wholly in English, whatever the language of the session: it
  keeps the request of the user translated faithfully, never summarized, in `Request` and the limits no task may
  cross in `Constraints`, gives the executor a `Starting point` (files to read and a baseline command) and
  a `Progress` checklist, numbered acceptance criteria that each task `Covers:`, and each task a `High risk:` line.
  A header under the title holds the `Status` of the plan (`planned`, `building`, `built` or `partial`), its overall
  `Risk`, the `Reference` it comes from, the date it was `Created` and its estimated `Size`; an `Iterations`
  section at the end keeps the outcome of every build of the plan.
  Tasks are sliced by behaviour, about 400 changed lines as a guide, update the help and docs of what they change,
  and list their tests first, each `new` (fails before the change) or `kept` (holds the previous behaviour): every
  observable effect of each requirement, the behaviour of the code that calls what they change, and a differential
  check against the base version for a high-risk task. The planner makes no choice of its own: whatever the request,
  the docs, the code or a rule do not settle is asked, however minor, and an unanswered question is asked again;
  only a choice the user explicitly leaves to it is recorded, as `Delegated:` in `Decisions`. Before the interview,
  a brainstorm drafts two to four approaches, walks the change against the cases
  the request does not consider (inputs, failures, existing state, interactions, compatibility, operation,
  security), runs a pre-mortem and estimates the size; the interview proposes a split first when the plan is too
  big, then the approach, at most four questions per round. Adjusting a plan never rewrites a task already built:
  what changes it goes in a new task.
  A plan keeps its path from its first write: adjusting it, also within the same session or when its scope or title
  changes, edits the sections that change in place, never renames, copies or writes it whole again.
- The skills plan, review and audit name their files as the project names its plans and reports, by the convention
  of `AGENTS.md`, of `polix.yaml` or of the files already in the folder; their former names are only the fallback.
- The skill build launches one `polix:builder` for the whole plan instead of one per task in waves. It launches
  `polix:reviewer` itself, against the plan, instead of following the skill review, and has the builder fix the
  blocking and major findings up to twice, reviewing again after each fix. A plan is `built` only when every task is
  done, every acceptance criterion met (or a manual step left to the user) and the last review has no blocking nor
  major finding. A task left `[-]` is tried again by the next build. The reports of a run are kept next to the plan,
  `<plan>.iterNN.md` and `<plan>.revNN.md`; a run that did not end resumes from them at the first step not done, or
  is closed as `interrupted` when the plan was adjusted since, and at the end they are merged into the `Iterations`
  of the plan and deleted. Without subagents, as in Codex, the session plays the builder and the reviewer and says
  that the review is not independent.
- The agent `polix:builder` implements the plan from a task to the end without stopping nor asking: it runs the
  baseline, writes the tests before each change, records each departure from the plan, and marks each task of
  `Progress` `[x]` only when its tests and verification pass, `[-]` otherwise, removing or skipping the tests of a
  `[-]` task that still fail; it also fixes the findings of a review report, reading the reports of the earlier
  builders of the run first.
- The agent `polix:reviewer` has two modes: against a plan, from the skill build, where the decisions, the scope,
  the departures and the findings skipped in earlier runs are never findings again; and against an intent, from the
  skill review, which no longer takes a plan. It reports only what the lines the change adds or alters introduce,
  and keeps severities, categories and verdicts in English whatever the language of the report.

## [0.3.0] - 2026-11-11

### Added

- Every hook polix registers, in `.claude/settings.json` and `.codex/hooks.json`, the session start update included,
  carries `"statusMessage": "polix"`: both agents show `polix` next to their spinner while the hook runs, so the user
  knows who the wait is on. Run `polix install` again to add it to the hooks of an earlier release; every other hook
  is kept.
- The event `subagent_start`, a subagent that starts, with the subagent type as `actor`, from the `SubagentStart` of
  Claude Code and of Codex: its injects and the failures of its runs reach the subagent as context before its first
  tool use, so a subagent that only reads, such as a reviewer, gets the rules too. It takes `run`, `inject` and
  `notify`, never blocks, and every inject acts there every time, as on `start`; it gets neither the guidance nor the
  requirements of the main session. It makes the once-only injects due again for its subagent type only, while a
  `start` of the session still resets every actor. `polix install` registers `SubagentStart` for both agents;
  `polix doctor` warns when the settings of an earlier release lack it, and `polix install` adds it.
- The verb `notify`, a message for the user that never reaches the agent nor spends its context: `notify: <message>`,
  or `notify: { message: <message>, always: true }`, placeholders allowed, on every event. The agent shows it as
  `polix: <message>`, the `systemMessage` of the hook. It shows once per session for each entry and text it expands
  to, whatever the actor, and never again in that session, not even after a compaction or for a subagent;
  `always: true` shows it every time its entry applies. Each notice shown is a `notify` decision of the log, which
  `polix log` lists, and a notice that did not show because its hook call was blocked, by its own event or by
  another one of the call such as the commit of a command, stays due. `polix config fmt`
  writes `always` before `message`, and `polix workflow graph` draws it with its message.
- polix finds the files a command changed by its effect, not only by its command line, so a Python script, a `bash -c`
  or a `find -delete` no longer slips past the workflow. When `polix.yaml` has `guardrails.protected_files` or an entry
  on `pre_edit` or `post_edit` (`format_on_edit` included), a `pre_command` its entries let run (or, on a line that
  commits, its `pre_commit`) writes, after them, an observed `snapshot` line with the content hash, the HEAD commit,
  what git moves without HEAD and the `tool_use_id` of the call (the command line on Codex), and its `post_command`,
  also after a failed command, compares the content with it. A protected file the command changed is put back, or
  removed when it did not exist, each on its own, and the command is refused naming it, logged as a `deny` of
  `guardrails.protected_files`. Any other changed file is evaluated in the same call as a `pre_edit` and a `post_edit`:
  it is formatted and its rules reach the agent, while a `block` or a failing `run` there only informs, since the edit
  already happened; a file the command removed is not evaluated. A command that moves HEAD (a pull, a checkout, a
  commit), `refs/stash` (a `git stash`) or an operation stopped halfway (a merge, a cherry-pick, a revert, a rebase or
  `git am` stopped on its conflicts, a merge or a revert with `--no-commit`, a merge with `--squash`) is left alone,
  logged as a `skip` of `builtin`, and past 25 changed files the agent only gets the count. Each snapshot is compared
  once: the `post_command` writes an observed `watched` line with its key, so a later command of the same line never
  pairs with an old snapshot. It costs two content hashes per command, only in a repository whose workflow watches the
  edits; the check of the command line before it runs is unchanged, and files git ignores are still guarded only by it.

### Changed

- The shortcut `guardrails.run_before_done` is now `guardrails.run_on_stop`, named after the event `stop` its entries
  go to. A `polix.yaml` that still writes `run_before_done` is an invalid workflow: `polix config check` reports the
  unknown key and the hooks block edits and commands until it is renamed. Set `requires:` to this release in a file
  that uses `run_on_stop`, so an older polix asks to update instead of reporting the key as unknown.
- `requirements` also lists `git`, which polix itself runs: it is added at the end of a non-empty list that does
  not name it, so the OK line of `polix doctor` counts it. A missing git is still the `fail` of the area `git` of
  `polix doctor`, as the hook and the requirements look the programs up only once git runs.
- `polix config fmt` and `polix config check` take a workflow file as an argument, as `examples/polix.yaml`, to
  format or validate it in place of the `polix.yaml` of the repository: `--dir` names a repository, as `git -C`
  does, so it never reached such a file. `check` validates it with the rules and branches of the repository and
  names it in its problems; `fmt` needs no repository and refuses the file together with `--dir`.
- `polix config fmt` writes the flags `always` and `once` first in the long form of `run`, `inject` and `block`, and
  the message last; the unknown key problems of `polix config check` list the keys in the same order.
- `polix config fmt` writes the conditions `actor` and `finished` first in `when` and `unless`, before `branch` and
  `changed`, so who acts reads before what changed; the unknown condition problem of `polix config check` lists them
  first too.
- The verbs each event allows are one table, the same for Claude Code and Codex: `run`, `inject` and `notify` on
  `start`, `subagent_start`, `post_edit` and `post_command`; `run`, `inject`, `block` and `notify` on `prompt`,
  `pre_edit`, `pre_command` and `pre_commit`; `run`, `block` and `notify` on `stop` and `subagent_stop`. The problem
  of `polix config check` for any other verb names the event, the verb, why and the verbs the event allows.
- `polix config check` reports a notice a later gate could swallow: a `notify` followed in its event by an entry
  that may block it, a `block` or a `run` on an event other than `start`, `subagent_start`, `post_edit` and
  `post_command`, on every event, the two stops included. A blocked event shows the user no message, so the problem,
  at the line of the `notify`, names the line of that entry and asks to move the notice after it or into its
  message.
- `polix config check` reports an entry that never runs: one that follows, in the same event, a `block` without
  `when`, `unless` or `once`, as `never runs: the entry of line M always blocks the event`, at the line of the later
  entry. `stop` and `subagent_stop` are left out, since the loop guard lets the later entries run. A `polix.yaml`
  with such an entry is now an invalid workflow, and its hooks block edits and commands: move the entry before the
  block, give the block a `when`, `unless` or `once`, or remove the entry.
- The messages of polix for the user, such as a log that cannot be read, an unknown content hash or the loop guard
  letting the agent stop, are now the `systemMessage` of the JSON the hook writes on exit 0, each as
  `polix: <message>`, instead of lines on stderr that neither agent reliably showed. The hook writes each field of
  that JSON only when it has something and the native event accepts it, since Codex fails a hook on a field it does
  not accept. A blocked event shows them to nobody, as neither agent reads its output but the reasons: each one is
  logged as a `skip` decision of the action `message` that says it was not shown, also when another event of the
  same call, as the commit of a command, is the one that blocks. The warning of a workflow that requires a newer
  polix no longer repeats the prefix `polix:`.

## [0.2.0] - 2026-11-10

### Added

- The skill `/polix:build`, which implements a plan of the folder of plans with one `polix:builder` per task, several
  at once on tasks that do not depend on each other, updates the Markdown docs of the project (never `AGENTS.md`,
  `CLAUDE.md` nor a protected file), then reviews the whole change as `/polix:review` does and checks each acceptance
  criterion of the plan. It never commits nor fixes the findings.
- `requirements:` in `polix.yaml`, the programs a repository needs on the PATH, as `[go, golangci-lint]`. On the
  first prompt of a session the hook tells the AI which ones are missing and asks it to install them, or to ask the
  user to, before anything else; it tells it again after a start of the session or when the missing set changes.
  `polix doctor` warns once per missing program. Neither ever blocks. Names are written without extension: on
  Windows the lookup tries the extensions of `PATHEXT`. `polix config check` rejects an empty name, a name with
  spaces around it, a path and a repeated name.

### Fixed

- A review (`finished`), a `run` that passed and a `once` reminder are no longer asked again on a branch made from
  the commit they were recorded on, as `git checkout -b` after a review gives: they count on the current branch or on
  another one with the same HEAD commit, the files of their scope still compared. The observed lines `finished` with
  a hash, `passed` and `blocked` carry that commit as `head`, shown by `polix log --json`; older lines without it and
  repositories without commits still match by branch only.
- A commit in another repository, as `git -C ../other commit` run from a session in this one, no longer fires the
  entries of `pre_commit` of this repository; `protected_files` and `forbidden_commands` still apply to it.
  Only a line of plain `git [-C <folder>] add|commit` commands, with nothing the shell expands, whose commit folders
  are outside this repository's folder and inside another existing repository counts as such (on Windows, `-C`
  folders written with their drive); anything else, a linked worktree of this repository included, keeps the gates.

## [0.1.0] - 2026-11-08

The first public release: declarative guardrails for Claude Code, where one `polix.yaml` decides what the agent may
not touch, what must pass and what runs at every step.
Claude Code is the supported agent; Codex support is not implemented.

### Added

- The engine, `polix hook claude`, the entry point of the Claude Code hooks: it reads each hook call on stdin, blocks
  with the reasons for the agent, injects context and runs commands, in milliseconds per call.
- A built-in protection of the state of polix (`<git-dir>/polix/`), applied whatever the workflow says.
- `polix.yaml` `version: 1`, with `requires:` to pin the oldest polix a repository needs.
- `guardrails:`, the basics as five short lists: `protected_files`, `forbidden_commands`, `protected_branches`,
  `format_on_edit` and `run_before_done`.
- `on:`, the entries of each event (`start`, `prompt`, `pre_edit`, `post_edit`, `pre_command`, `post_command`,
  `pre_commit`, `subagent_stop` and `stop`), each with `when`, `unless` and one action.
- The conditions `branch`, `var`, `path`, `changed`, `file`, `contains`, `command`, `writes`, `exit`, `actor`,
  `finished`, `changed_lines`, `changed_files`, `risk_score`, `not` and `any`.
- The verbs `block` (with `once` for a reminder), `run` and `inject` (with `always`), the placeholders, `vars` taken
  from the branch name, the built-in `guidance` and a loop guard on stop (`max_stop_retries`).
- Rules in `ai/rules/*.yaml` (or `rules.path`): `inject: { rules }` injects only the rules whose scope matches the
  edited path, `run: { rules: changed }` runs the checks of the deterministic rules a change touches, and
  `polix rules check` (with `--changed` and `--base`) runs them in CI.
- `polix config check`, which validates `polix.yaml` and the rules, and `polix config fmt`, which formats
  `polix.yaml` in place keeping every comment (`--check` only reports).
- `polix graph`, which prints the workflow as a Mermaid diagram.
- `polix log`, which prints the last entries of the state log (`--tail`, `--json`).
- `polix risk`, which prints the lines, files and risk score of a change file by file (`--changed`, `--commit`),
  weighted by `risk.weights`.
- `polix doctor`, which checks that the machine and the repository are ready for polix (`--hook`, `--offline`).
- `polix install` and `polix uninstall`, which set up and remove the plugin of the user and the hooks of the
  repository in `.claude/settings.json`.
- Self update: `polix update` replaces the binary with a checked release and refreshes the plugin (`--check`,
  `--version`), and the session start hook runs it at most once an hour.
- Static binaries for Linux, macOS and Windows on amd64 and arm64, published with `checksums.txt`, and the
  installers `install.sh` and `install.ps1`, which check the download before installing it.
- The plugin `polix` for Claude Code, embedded in the binary: the skills `workflow`, `add-rule`, `doctor`, `init`,
  `plan`, `review` and `audit`, and the agents `workflow-author`, `rules-author`, `builder`, `reviewer`,
  `rules-reviewer` and `auditor`, each run only when the user or the workflow asks for it.

### Known limits

- Codex is not implemented: `polix hook codex` and `polix install --agent codex` exist, but were never tested
  against a running Codex, and `polix install` sets up only Claude Code unless `--agent codex` is passed.
- Releases are not signed: `checksums.txt` protects against a corrupt or swapped download, not against someone who
  can publish releases of the repository.
- The condition `pr`, on the state of the pull request, is not implemented.
- The rest of the known limits are in [docs/polix.md](docs/polix.md#known-limits).

[Unreleased]: https://github.com/mlophez/polix-ai/compare/v0.18.0...HEAD
[0.18.0]: https://github.com/mlophez/polix-ai/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/mlophez/polix-ai/compare/v0.16.2...v0.17.0
[0.16.2]: https://github.com/mlophez/polix-ai/compare/v0.16.1...v0.16.2
[0.16.1]: https://github.com/mlophez/polix-ai/compare/v0.16.0...v0.16.1
[0.16.0]: https://github.com/mlophez/polix-ai/compare/v0.15.0...v0.16.0
[0.12.1]: https://github.com/mlophez/polix-ai/compare/v0.12.0...v0.12.1
[0.12.0]: https://github.com/mlophez/polix-ai/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/mlophez/polix-ai/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/mlophez/polix-ai/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/mlophez/polix-ai/compare/v0.8.1...v0.9.0
[0.8.1]: https://github.com/mlophez/polix-ai/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/mlophez/polix-ai/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/mlophez/polix-ai/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/mlophez/polix-ai/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/mlophez/polix-ai/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/mlophez/polix-ai/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/mlophez/polix-ai/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/mlophez/polix-ai/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/mlophez/polix-ai/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/mlophez/polix-ai/releases/tag/v0.1.0
