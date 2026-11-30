# Rule

## Concept

A rule is one rule of the folder of rules (`rules/` below path of polix.yaml, `ai/rules/` by default): how the code
of the project must be written. Polix reads its fields (id, kind, subject, description, scope, deterministic, check)
and requires them all, check when deterministic; any other key belongs to the skills that write and use the rules.

The domain also holds what a folder of rules is once loaded (`Loaded`, `Folder`), the format of its files (`Source`,
`Formatted`), and the run of the checks that decide the deterministic rules (`Run`, `Outcome`, `Result`).

It is not the workflow (`workflow.Workflow`), which only says how the checks are run (its runners), nor the judgment of
a rule that is not deterministic, which is the job of the reviewer.

## Language

- **Deterministic**: a rule a file decides (`Check`, a script or a test); the others are judged by a reviewer.
- **Check**: the file that decides a deterministic rule, relative to the root with slashes.
- **Scope**: the globs of the files a rule applies to; the whole project is `["**"]`.
- **Kind**: the type of constraint of a rule, one of a closed list (layout, dependency, declaration, naming, purity,
  data, flow, metric, testing, docs, convention, unknown).
- **Run**: one invocation of the checks of one or several rules; several share it through the placeholders of a runner.
- **Settle**: decide the rules of a run from its outcome.
- **Retired file**: `retired.yaml`, no longer read; a folder that holds it has a problem.
- **Repeated id**: an id an earlier rule already has; a deleted rule frees its id.
- **Strict reading**: a reading that admits no invalid rule, and where it stops (`Loaded.Strict`).

## Invariants

- A rule has an id, a description, a known kind, a subject, a scope and says whether it is deterministic: it reads
  `ID`, `Description`, `Kind`, `Subject`, `Scope` and `DeterministicMissing`; a deterministic rule names a check and
  only a deterministic one does: it reads `Deterministic` and `Check`; the check is not an absolute path. Each error
  names the rule ("rule %s has no kind", "rule %s is deterministic but names no check", ...).
- A loaded folder: no rules, problems nor repeated ids with `Err`; `Err` comes with `Strict`; the repeated ids are the
  last problems; no rules nor files without the folder: it reads `Rules`, `Problems`, `Repeated`, `Err`, `Strict`,
  `Exists` and `Files`. `Rules.Loaded` turns a broken result into `Loaded.Fail` with the error.
- A folder has a path relative to the root with slashes, rules ordered by id and each valid, files named without a
  folder: it reads `Dir`, `Rules` and `Files`.
- A formatted folder has the data of each changed file and no more, and its changed files and problems sorted by name:
  it reads `Changed`, `Data` and `Problems`. `Folder.Format` turns a broken result into `Formatted.Fail`.
- A result is of a valid rule with a check: it reads `Rule` ("rule %s has no check to have a result").
- A run decides at least one rule, each with a check, and has an argv when it has several: it reads `Rules` and `Argv`
  ("a run decides at least one rule", "rule %s has no check to run", "a run of several rules needs a command"). A rule
  that is not valid but has a check still runs.
- A selection of the changed rules needs `Run`, and only it takes changed files: it reads `Run`, `OnlyChanged` and
  `Changed`.
- An outcome has no invariant beyond its types.

The domain declares no named error: each is a text that names the rule or the file.

## Operations

- `Rule.HasCheck()`: whether a file decides the rule.
- `Kind.All()`, `Kind.Known()`: a copy of the kinds, and whether the kind is one of them, case sensitive.
- `Result.Passed()`, `Result.Tail()`: whether the check passed, and the last `TailLines` non-empty lines of its
  output followed by the error, each cut to `MaxLineLen` bytes.
- `Results.Failed()`: the results whose check failed, in order.
- `Rules.Matching(paths)`: the rules whose scope matches one of the paths; one without scope applies to all.
- `Rules.Repeated()`: one problem per rule whose id an earlier rule has, naming both files.
- `Rules.Loaded(retired, files, exists, err)`: the `Loaded` of a folder: every rule ordered by id, stably, the problems
  of the retired file, of the invalid rules and of the repeated ids, and where a strict reading stops.
- `Loaded.Fail(err)`: the copy with no rules, problems nor repeated ids, and `err` as `Err` and `Strict`.
- `Selection.Narrow(rs)`: every rule, or with `OnlyChanged` those matching the changed files; it ignores `Run`.
- `Source.Format()`: the formatted data of a rules file: rules first, the keys of a rule in their order, one blank line
  between rules; the error tells why it cannot be formatted.
- `Folder.Format()`: formats every file, in the order of the names, into the changed ones and the problems.
- `Formatted.Fail(problem)`: the copy with nothing to write and `problem` its only problem.

## Policies

- `Rules.Plan(wf)`: the runs that decide the rules with a check, grouped as the runners of the workflow group them
  (`workflow.Workflow.CheckCommands`).
- `Run.Settle(o, wf)`: the results of the run from its outcome; a shared run that failed gives instead a run of each
  rule alone with the argv of the workflow for it (`workflow.Workflow.CheckCommand`), unless that argv is the shared
  one for every rule, then every rule fails with the shared output.

## References

- `workflow.Workflow` in `Rules.Plan` and `Run.Settle`: the runners of the checks.
