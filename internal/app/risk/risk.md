# Risk

## Concept

The risk of a change is a judgment over its diff: how much it should worry, weighing the lines of each file by where
it lives with the weights of `risk.weights` of the workflow. It gives a score, the one the condition `risk_score`
compares, and the share of each file in it.

It is not the diff: the sizes of the change are the domain `diff`, and the risk only reads them. It stores
nothing: the score and the contributions are computed from the diff and its weights on every call, and it never
reads git nor polix.yaml.

## Language

- **Risk**: how the workflow weighs a change: its weights, in the order of `risk.weights`.
- **Weight**: a glob and a factor of `risk.weights` (`workflow.Weight`).
- **Factor**: the weight of a file, from the first valid weight whose glob matches it, else `DefaultFactor` (1.0).
- **Contribution**: the share of one file in the score: `Factor` times log2(1 + `Lines`).
- **Score**: the sum of the scores of the contributions, rounded half away from zero.

## Invariants

- Every weight of a risk is valid: it reads `Weights` (`risk: %w`, wrapping `workflow.Weight.Valid`).
- A contribution has a path: it reads `Path` (`contribution: empty path`).
- A contribution counts no negative lines: it reads `Lines` (`contribution %q: negative line count`).
- The factor and the score of a contribution are finite and not negative: they read `Factor`
  (`contribution %q: invalid factor`) and `Score` (`contribution %q: invalid score`).

`Contributions` drops a contribution that is not valid and skips a weight that is not valid.

## Operations

None: no method returns a changed copy of a `Risk`; its measures are the policies below.

## Policies

- `Risk.Contributions(d)`: the contribution of each change of the `diff.Diff`, the highest score first, then by
  path; the factor of a change is the `Factor` of the first valid `workflow.Weight` of `Weights` whose `Glob`
  matches its path (`workflow.Weight.Valid`).
- `Risk.Score(d)`: the sum of the scores of `Contributions`, rounded.

None returns an error.

## References

None: `Weights` are values of the workflow, not an aggregate held by ID, and `diff.Diff` comes as a parameter.
