# Diff

## Concept

A diff is a change of the repository measured by its size: one `Change` per file, with its added and deleted lines
or marked binary. From those sizes it gives the lines and the files it touches.

It is not the content of the change: it holds no text of the lines. It does not read git either: the size of each
change comes as a value, so every measure is pure. It does not judge the change: how risky it is, weighed by where
each file lives, is the domain `risk`.

## Language

- **Change**: the size of the change of one file, by its path relative to the root with forward slashes.
- **Binary**: a change whose lines are not counted; both counts are zero.
- **Lines**: the added plus the deleted lines.
- **Count**: how many files changed, deleted and binary included.
- **Narrow**: keep only the changes whose path matches some globs.

## Invariants

- Every change of a diff is valid, and no path is repeated: it reads `Changes` and their `Path`
  (`diff: path %q repeated`).
- A change has a path: it reads `Path` (`change: empty path`).
- A change counts no negative lines: it reads `Added` and `Deleted` (`change %q: negative line count`).
- A binary change counts no lines: it reads `Binary`, `Added` and `Deleted`
  (`change %q: a binary change counts no lines`).

The operations do not call `Diff.Valid`: the caller validates the diff it builds.

## Operations

- `Diff.Narrow(patterns)`: returns a copy with the changes whose path matches any glob; no globs keep every change.
- `Diff.Lines()`: the sum of the lines of its changes.
- `Diff.Count()`: the number of its changes.
- `Change.Lines()`: `Added` plus `Deleted`.

None returns an error.

## Policies

None.

## References

None.
