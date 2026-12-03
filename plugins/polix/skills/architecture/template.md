# Architecture of <scope>

<Date as YYYY-MM-DD.
Base: `git rev-parse --short HEAD`, branch, and whether working tree had uncommitted changes.
Scope and dimensions measured, and whether scores hold only for scope.>

## Summary

<One line per dimension measured: `<dimension>: <score>/5`, or `unscored`, and its reason.
Then agent traps and unmodeled cases found, and how many have `no mechanical guard`.
Then three recommendations that matter most, each with solution recommended.>

## Metrics

<Graph: modules and edges, every cycle, modules with highest fan-in, fan-out and instability.
External reach: each external dependency and modules that import it.
History: commits sampled, hotspots, co-change pairs without import, spread and fix concentration.
Each metric with the command that produced it, or `approximate`.>

## Dimensions

<One subsection per dimension measured, in rubric order:

### <Dimension>: <score>/5

<Why it meets that level and not the next, the metrics it rests on and each finding at `file:line`.>

Weakness: <the main weakness, at `file:line`: what holds it below 5, or at 5, what would bring it down first>.

<In conformance, also challenge of declared architecture: each constraint that protects nothing, costs more than it
protects, contradicts another or is bypassed, with constraint or rule it names.>>

## Agent traps

<One subsection per trap, ranked: confirmed by history first, then `no mechanical guard`, then rest:

### T<n>. <title> (<kind>)

Where: <`file:line`>.
Scenario: <the change an agent would make, what breaks and why no check fails>.
Confirmed by: <the commit, or none>.
Guard: <the first viable guard of the rubric, or `no mechanical guard` and the note it needs>.>

<Or "none" with kinds walked.>

## Unmodeled cases

<One subsection per case, ranked as traps:

### U<n>. <title> (<family>)

Case: <what happens and when>.
Owner: <the module that should handle it and why none does today, at `file:line`>.
Guard: <the first viable guard of the rubric, or `no mechanical guard` and the note it needs>.>

<Or "none" with families walked.>

## Strengths

<Only what a recommendation could undo and must be kept, each with evidence at `file:line`.>

## Recommendations

<One subsection per recommendation, sorted by priority, then dimensions improved, then effort:

### R<n>. <title> (<priority>)

Dimensions: <the dimensions it improves>.
Evidence: <the findings at `file:line` and the metrics>.
Impact: <what it costs today and what it unlocks>.
Effort: <low, medium or high>.

<For a high one, two or three solutions:

- **A. <idea>**: <how it works>.
  Pros: <what it gains>. Cons: <what it costs>. Effort: <low, medium or high>. Risk: <low, medium or high>.

Recommended: <the letter>, because <reason>.
Sketch of recommended one, before and after, in language of project.>

<For any other one: Direction: <the change to make, in one or two lines>.>>

## Coverage

<Modules read whole, those read only by surface, those left out and why.>

## Pending

<What could not be measured and why: missing tool, short history, part too large to read.>
