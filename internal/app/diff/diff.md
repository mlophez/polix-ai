# Diff

## Concept

A diff is a change of the repository measured by its size: one `Change` per file, with its added and deleted lines
or marked binary. From those sizes it gives the lines and the files it touches and a risk score that weighs the lines
of each file by where it lives.

It is not the content of the change: it holds no text of the lines. It does not read git either: the size of each
change and the weights of the workflow come as values, so every measure is pure.

## Language

- **Change**: the size of the change of one file, by its path relative to the root with forward slashes.
- **Binary**: a change whose lines are not counted; both counts are zero.
- **Lines**: the added plus the deleted lines.
- **Count**: how many files changed, deleted and binary included.
- **Narrow**: keep only the changes whose path matches some globs.
- **Factor**: the weight of a file, from the first weight of the workflow whose glob matches it, else
  `DefaultFactor` (1.0).
- **Contribution**: the share of one file in the risk: `Factor` times log2(1 + `Lines`).
- **Risk**: the sum of the scores of the contributions, rounded half away from zero.

## Invariants

- Every change of a diff is valid, and no path is repeated: it reads `Changes` and their `Path`
  (`diff: path %q repeated`).
- A change has a path: it reads `Path` (`change: empty path`).
- A change counts no negative lines: it reads `Added` and `Deleted` (`change %q: negative line count`).
- A binary change counts no lines: it reads `Binary`, `Added` and `Deleted`
  (`change %q: a binary change counts no lines`).
- A contribution has a path: it reads `Path` (`contribution: empty path`).
- A contribution counts no negative lines: it reads `Lines` (`contribution %q: negative line count`).
- The factor and the score of a contribution are finite and not negative: they read `Factor`
  (`contribution %q: invalid factor`) and `Score` (`contribution %q: invalid score`).

The operations do not call `Diff.Valid`: the caller validates the diff it builds. `Contributions` drops a
contribution that is not valid and skips a weight that is not valid.

## Operations

- `Diff.Narrow(patterns)`: returns a copy with the changes whose path matches any glob; no globs keep every change.
- `Diff.Lines()`: the sum of the lines of its changes.
- `Diff.Count()`: the number of its changes.
- `Change.Lines()`: `Added` plus `Deleted`.
- `Diff.Contributions(weights)`: the contribution of each change, the highest score first, then by path.
- `Diff.Risk(weights)`: the sum of the scores of `Contributions`, rounded.

None returns an error.

## Policies

- `Diff.Contributions(weights)` and `Diff.Risk(weights)` read the `workflow.Weight` of the workflow: the factor of a
  change is the `Factor` of the first valid weight whose `Glob` matches its path (`workflow.Weight.Valid`).

## References

- `workflow.Weight` in the parameters of `Contributions` and `Risk`: the weights by glob; the diff never holds them.
