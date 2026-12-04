# Workflow

## Concept

The workflow is polix.yaml, the rules of the process the agents follow in a repository: for each neutral event, an
ordered list of entries, each with optional `when` and `unless` conditions and an action with one verb (run, inject,
block, notify or warn); plus the variables, the base branches, the required programs, the protected files, the forbidden
commands, the loop guard, the runners of the checks of the rules, the weights of the risk score and the gates of git
(githooks). The shortcuts of the section guardrails are expanded into entries and protections when the file is loaded.

Its vocabulary is closed: an unknown event, condition, verb or key is a problem, never a rule that silently stops
applying, and a name of the old vocabulary is reported with its new spelling. It is not the log of what was done
(`state.State`), nor the reading and decoding of the file, which belong to the adapters.

## Language

- **Event**: a neutral moment of the agent (`Events`: start, prompt, skill, subagent_start, pre_edit, post_edit,
  pre_command, post_command, pre_commit, post_commit, subagent_stop, stop).
- **Entry**: a condition and an action on one event (`Entry`).
- **Verb**: what an action does (`VerbRun`, `VerbInject`, `VerbBlock`, `VerbNotify`, `VerbWarn`).
- **Condition**: a `when` or an `unless` of an entry (`Cond`), of the names of `Conditions`.
- **Measure**: a condition that holds from a number up (`Measures`: changed_lines, changed_files, risk_score).
- **Guardrails**: the shortcuts that expand into entries and protections (`Guardrails`), builtin included.
- **Builtin**: the built-in good practices, all on when polix.yaml leaves them out.
- **Protected file**: a path glob no agent writes (`ProtectedFile`).
- **Forbidden command**: a command glob no agent runs (`ForbiddenCommand`).
- **Githooks**: the gates git runs on every commit, with a vocabulary of their own (`GithookEvents`).
- **Runner**: how the checks of the rules whose file matches a glob run (`Runner`).
- **Invocation**: one run of a runner covering one or several checks (`Invocation`).
- **Weight**: the factor of the files of a glob in the risk score (`Weight`).
- **Folder of the AI**: the folder of rules, plans, reports and tasks (`PolixPath`).
- **Problem**: one problem of a workflow, one line as `polix config check` prints it (`Problem`).

## Invariants

- The workflow has version 1, a valid folder of the AI, a `requires` that is a version, a loop guard that is not
  negative, no empty base branch, program names alone and without repeats, protected files and forbidden commands
  with their glob, valid variables, known events with valid entries in a reachable order, valid githooks, valid rules
  and valid weights: `Workflow.Valid` reads every field and returns an `InvalidError` with every problem, one per line,
  in the order of the file.
- The folder of the AI is not absolute, the root, outside the root nor a glob: `Workflow.ValidPath` reads `Path`.
- An entry has known keys, exactly one verb and conditions of the right shape: `Entry.Valid` reads `When`, `Unless`,
  `Action`, `Keys` and `OldIf`; what depends on the event or on the vars is left to `Workflow.Valid`.
- An action has known keys and exactly one verb of the right shape: `Action.Valid`; a run has exactly one of command or
  rules (`Run.Valid`); an inject exactly one of file, text or rules (`Inject.Valid`); a block, a notify and a warn a message
  (`Block.Valid`, `Notify.Valid`, `Warn.Valid`); all reading their `Keys`.
- A variable has known keys and a branch expression that compiles: `Var.Valid` reads `Branch` and `Keys`.
- A forbidden command has a pattern: `ForbiddenCommand.Valid` reads `Pattern`. A protected file has a glob:
  `ProtectedFile.Valid` reads `Glob`.
- A measure is not negative: `Measure.Valid` reads `AtLeast`.
- A weight has a glob and a finite factor that is not negative: `Weight.Valid` reads `Glob` and `Factor`.
- The rules have known keys and valid runners; a runner has a glob and an argv, known placeholders and `{files}` or
  `{dirs}` only as a whole argument: `Rules.Valid` and `Runner.Valid` read `Keys`, `Run`, `Glob` and `Argv`.
- An invocation covers at least one check, each once, and a command when it covers several: `Invocation.Valid` reads
  `Checks` and `Argv`.
- The section guardrails has valid items: `Guardrails.Valid` reads its items; `GuardrailItem.Valid` reads `Problems`
  and `Text`, `GuardrailForbidden.Valid` reads `Problems` and `Pattern`, an item of forbidden_skills
  (`GuardrailForbidden.skillValid`) reads `Problems` and `Pattern`, not blank and without a leading `/`,
  `GuardrailCheck.Valid` reads `Problems` and
  `Run`, `Builtin.Valid` reads `Problems`, and `GuardrailProblem.Valid` reads `Text` and `Line`.
- What polix.yaml loads is never an error without the file, nor a workflow with an error that stops the reading, nor
  a workflow with problems without them: `Loaded.Valid` reads `Workflow`, `Exists` and `Err`.
- A `TooOldError` names both versions (`Requires`, `Running`); an `UnknownKeyError` names its line (`Line`).

The errors are `InvalidError`, `TooOldError`, `UnknownKeyError` and plain errors.

## Operations

- `Workflow.Loaded(guardrails, exists, err)`: what polix.yaml loads: the default workflow without the file, no workflow
  with an error that stops the reading, else the workflow with its problems and those of the guardrails as one
  `InvalidError`.
- `Loaded.Fail(err)`: the copy with no workflow and `err`.
- `Workflow.Guard(g)`: the copy with the guardrails applied: the builtin, its forbidden presets first and the entries
  of the shortcuts in `On` and `Githooks`; without the format and check of the polix files when the path is not valid.
- `Workflow.ExpandGithooks()`: the copy with an entry first in start that runs `polix install --githooks` when
  githooks has entries; the workflow as it is otherwise.
- `Guardrails.Expand(on, rules)` and `Guardrails.Githooks(githooks)`: the entries of `on` and of githooks with those the
  shortcuts expand into, those of forbidden_skills first on `skill`; an item with problems expands into nothing.
- `Guardrails.Protected()` and `Guardrails.Forbidden()`: the valid items of protected_files and forbidden_commands.
- `Guardrails.Problems(w)`: the problems of the shortcuts, a blank pattern or a leading `/` of forbidden_skills
  included, together with those of `w`, in file order; nil without any.
- `Workflow.Problems()`: every problem of the workflow, in file order.
- `Workflow.BaseBranches()` and `Workflow.Bases(base)`: the branches a change may merge into, `DefaultBase` without any,
  or the one asked.
- `Workflow.PolixPath()` and `Workflow.RulesPath()`: the folder of the AI cleaned, and its folder rules.
- `Workflow.ProtectedGlobs()`: the globs of the protected files.
- `Workflow.Programs()`: the required programs and git; nil without programs in requirements, also with only variables.
- `Workflow.Variables`: the required environment variables, from the map form of `requirements` (`programs` and
  `variables`, `workflow.RequirementsKeys`); the list form holds only programs. `Valid` reports an empty name, a name
  that is not POSIX and a name repeated within its list.
- `Workflow.ObservedSubagents()`, `Workflow.ObservesStart()`, `Workflow.CountsAgents()` and `Workflow.InjectsOnce()`:
  what polix writes to its log for the workflow.
- `Workflow.CheckCommand(check, id)` and `Workflow.CheckCommands(files, ids)`: the argv of the check of a rule, and the
  invocations of several checks grouped by runner.
- `Workflow.SessionContext(root)`: the context injected on every start, rendered from its template; empty if it fails.
- `Action.Verb()`: the verb the action holds, "" when none.
- `Cond.Measured(key)`, `Cond.Nested(key)` and `Cond.Strings(key)`: the value of a condition as a measure, a nested
  condition or a list of strings, with why when it is not one.
- `Problem.Hinted(place, name)`, `Problem.Known()` and `Problem.Renamed()`: the problem with the hint of its new
  spelling, and whether it is about a name this polix knows or a name of the old vocabulary.

## Policies

None. The workflow reads no value of another domain; the domains `state` and `version` read its vocabulary.

## References

None. It refers to no other domain: it imports only `internal/platform/semver`, `internal/platform/glob` and the
embedded templates.
