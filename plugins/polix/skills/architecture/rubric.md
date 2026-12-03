# Rubric of the architecture

Dimension gets level whose description it meets whole; levels 4 and 2 sit between their neighbours.

## Graph metrics

Build import graph between modules of whole repository, even when scope is smaller.

- Use language tool when installed, such as `go list -f '{{.ImportPath}} {{join .Imports " "}}' ./...`,
  `npx --no-install madge --json <src>` or `cargo metadata`.
- None: search import statements with `rg`, mark every metric `approximate`.
- Keep only edges between modules of repository; count external dependencies apart, per module.

Compute:

- **Fan-in** and **fan-out** of each module: modules that import it and modules it imports.
- **Instability** of each module: fan-out / (fan-in + fan-out), from 0 (stable) to 1 (volatile).
- **Cycles**: each cycle of graph, with its modules.
- **Inverted edges**: each edge from a module to another more unstable than it.
- **External reach**: per external dependency (framework, driver, SDK, client), modules that import it.

## History metrics

Sample last 500 commits without merges of current branch:
`git log --no-merges -n 500 --name-only --format='commit %h %s'`.
Leave out commits touching more than 50 files, such as renames and formatting.
Fewer than 30 commits left: skip these metrics, say so in `Pending`.

- **Churn**: commits touching each file.
- **Hotspots**: files ranked high both by churn and by lines.
- **Co-change**: pairs of modules changed in same commit at least 5 times, and which import neither other.
- **Spread**: median and 90th percentile of modules touched per commit that adds a behaviour.
- **Fix concentration**: files touched most by commits whose subject starts with `fix`, `revert` or `hotfix`, in any
  case, and commits touching each.

## Cohesion

Each module has one responsibility; what changes together lives together.

- Metrics: lines and files per module, hotspots, share of commits of a module that change only that module.
- Questions: can each module be named by one responsibility, without "and"?
  Grab-bag modules (`utils`, `common`, `helpers`, `misc`) that grow?
  Do files of a module use each other, or only share a folder?
- 5: every module has one nameable responsibility, no grab-bag, changes stay inside it.
- 3: several modules mix responsibilities, or a grab-bag module keeps growing.
- 1: no module has nameable responsibility, or one god module holds most logic.

## Coupling

Modules depend on few others, through narrow, explicit contracts.

- Metrics: fan-out per module (median and highest), edges per module, co-change pairs without import, size of
  interfaces and types crossing modules, shared mutable state.
- Questions: does a module reach internals of another?
  Does change of one module force changes in others that do not import it (hidden coupling)?
  Global or shared mutable state?
- 5: low fan-out everywhere, narrow contracts, no hidden coupling, no shared mutable state.
- 3: some modules with high fan-out or wide contracts, or a few pairs with hidden coupling.
- 1: most modules depend on most others, or modules share mutable state and change together.

## Growth

New behaviour: new code in one place, not changes spread across code.

- Metrics: spread of commits that add a behaviour, hotspots, files changing in most of them.
- Questions: what must change to add one more case of main concept (command, endpoint, provider)?
  Switch over kinds, registry or central file every new case edits?
- 5: new case is new module or file plus one line of wiring; spread stays at one or two modules.
- 3: new case edits a few known places, such as switch or registry, beside its own code.
- 1: new case edits many modules (shotgun surgery); hotspots are where every change collides.

## Replaceability

Piece can be swapped (adapter, external dependency, module) without changing others.

- Metrics: external reach of each external dependency, boundaries with an interface consumer owns.
- Questions: how many modules change to replace database, framework, provider or transport?
  Do framework or SDK types leak into domain?
  Could a module be swapped by another implementation of same contract without editing callers?
- 5: each external dependency lives in one adapter behind contract its consumer owns; domain never sees it.
- 3: main dependencies sit behind contracts, but some leak types or are imported by several modules.
- 1: external dependencies imported across code; domain built on their types.

## Dependencies

Dependencies point one way: no cycles; stable and abstract never depend on volatile and concrete.

- Metrics: cycles, instability of each module, inverted edges, edges from domain to infrastructure (IO, frameworks,
  transport).
- Questions: does domain core import infrastructure?
  Do stable modules, highest fan-in, depend on volatile ones?
- 5: no cycles, no inverted edges, domain imports no infrastructure.
- 3: no cycles, but some inverted edges or some infrastructure imports from domain.
- 1: cycles between modules, or domain depends on infrastructure throughout.

## Conformance

Code does what declared architecture says; checks enforce it.

- Metrics: constraints declared, those a test or linter enforces, violations found.
- Questions: does each layer, module and allowed dependency of docs match code?
  Which constraints rely only on reviewers?
- Challenge declared architecture itself, each finding with constraint or rule it names:
  - Constraint that protects nothing: breaking it would harm no dimension.
  - Constraint that costs more than it protects: forces detours, such as forward-only layers or copies.
  - Two constraints that contradict each other, or one code bypasses because impractical.
- `unscored` when nothing declares architecture: first recommendation, high priority: declare layers and allowed
  dependencies, check them with tests or linters.
- 5: code matches every declared constraint; tests or linters enforce main ones.
- 3: code matches most constraints, but some enforced by nothing, or docs out of date.
- 1: code contradicts declared architecture in several places.

## Testability

Logic testable alone, fast, without outside world.

- Metrics: test files per module, modules without tests, tests needing network, real clock, database or real file
  system, size of fakes.
- Questions: is logic pure, effects at edges?
  Can each collaborator be replaced in a test through a seam (interface, function, parameter)?
  Is architecture itself tested?
- 5: pure core tested without fakes, seams at every effect, every logic module with tests.
- 3: most modules tested, but some logic mixed with effects, or large fakes to test it.
- 1: logic needs real outside world to run, or most modules have no tests.

## Simplicity

No more structure than problem needs.

- Metrics: interfaces with single implementation and no test double (leave out contracts at a boundary),
  forward-only layers, modules nothing imports that are no entry point.
- Questions: does each abstraction serve a second implementation, a test or a boundary?
  How many hops from entry to logic?
  Configuration, generality or extension points nothing uses?
- 5: every abstraction serves a second implementation, a test or a boundary; no layer only forwards.
- 3: some abstractions or layers nothing needs, adding hops but not hiding logic.
- 1: indirection hides logic: forward-only layers, unused generality, dead modules.

## Agent safety

Agent editing code learns every invariant from files it touches; a check fails when it breaks one.

- Metrics: agent traps found and share with mechanical guard, unmodeled cases, declared conventions no check
  enforces, fix concentration, co-change pairs without import.
- Questions: can agent learn every invariant of a change from files it edits, or does one live elsewhere?
  Does new case need edit in a second place nothing checks, such as registry, list, doc or string?
  Are contracts between modules typed and checked, or strings and conventions?
  Does each failure, platform and concurrent run system meets have a module that handles it?
  Agent breaks declared convention: does a test or linter fail?
- 5: every invariant local or checked, every convention has mechanical guard, no case unmodeled, fixes do not
  concentrate.
- 3: main constraints have a check, but some conventions or paired edits rely on reading, or some cases have no
  module handling them.
- 1: most conventions rely on reading, invariants spread across files with no check, history fixes same files again
  and again.

## Agent traps

Trap: place where agent editing code will likely err and no check catches it.
Look for these kinds, in scope and in modules it imports:

- **Non-local invariant**: rule of a module that holds only because another file, far from it, keeps it.
- **Paired edit**: change right only when a second place changes too, such as registry, switch, list of names, doc,
  fixture or generated file.
- **Implicit convention**: naming, layout or ordering rule only existing code shows; no doc or check states it.
- **Stringly contract**: modules agree on key, path, format or message by literal strings, no type nor test tying
  both ends.
- **Misleading example**: two ways to do one thing, deprecated pattern still in use, or name saying other than code
  does; agent copies nearest example.
- **Silent default**: fallback, zero value or swallowed error turning wrong edit into wrong behaviour instead of
  failure.
- **Hand-edited generated code**: generated or vendored files nothing marks; agent edits them instead of source.

Each trap rests on code at `file:line`, a declared constraint, and, when history has one, a commit of fix
concentration or co-change pair confirming it.

## Unmodeled cases

Unmodeled case: case system meets and no module of architecture has a place to handle.
Look for these families:

- **Partial failure**: run stopping between two steps that change state, files or outside world.
- **Failing dependency**: command, network call, file or service that fails, times out or answers late.
- **Platform**: another operating system, architecture, shell, encoding or tool version code assumes.
- **Concurrency**: two runs at once, a retry, or run starting while another holds state.
- **Old state**: data, configuration or files of older version, or missing, reaching new code.
- **Boundary of a contract**: input crossing modules empty, too large or malformed, no module owning its validation.

Name module that should handle case and why none does today.

## Guards

Each trap and unmodeled case proposes first viable guard in this order:

1. Test or linter that fails when error happens, such as architecture test or dependency rule.
2. Rule of rules folder with a check that runs it.
3. Rule of rules folder without a check.
4. Note in agent instructions, such as `AGENTS.md` or `CLAUDE.md`.

Only a note viable: mark finding `no mechanical guard`.
