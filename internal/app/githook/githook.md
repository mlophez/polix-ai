# Githook

## Concept

A githook is one call of git to polix: one event of `githooks` of `polix.yaml`, the gates git runs on every commit,
whoever makes it. It knows the facts of the repository the entries of the event read (the branch, the root, the
files staged, the message of the commit) and the outcomes of the runs of its entries carried out so far, so an entry
after a run knows whether it passed.

It is not an event of the AI: the hooks of Claude Code and Codex are the domain `agent`. It does not evaluate the
entries either: that is the use case AnswerGithook (`internal/app/githook/features/answer`).

## Language

- **Event**: the event of `githooks` the call runs, one of `workflow.GithookEvents` (`pre_commit`, `commit_msg`).
- **Branch**: the current branch, empty on a detached HEAD.
- **Staged**: the files staged for the commit, relative to the root with slashes.
- **Message**: the message of the commit as git wrote it, comments included; only on `commit_msg`.
- **Comment**: the string that starts a comment line of the message; only on `commit_msg`.
- **Run**: the execution of one entry of the event; its output goes live to the terminal of the commit.
- **Outcome**: how a run ended: passed, or failed with its error.

## Invariants

- The event is one of `githooks`: it reads `Event` against `workflow.GithookEvents`
  (`unknown githooks event %q (githooks events: ...)`).
- Every staged file has its path: it reads `Staged` (`a staged file needs its path`).
- A message and a comment string come only with `commit_msg`: it reads `Event`, `Message` and `Comment`
  (`a message only comes with commit_msg`).
- An outcome is always valid: a run passes or fails with any error (`Outcome.Valid` never fails).

`Ran` does not call `Githook.Valid`: the caller validates the call it builds.

## Operations

- `Githook.Ran(err)`: returns the copy with one more outcome, failed with `err` or passed when nil, after the ones
  it had.
- `Outcome.Passed()`: reports whether the run passed (`Err` is nil).

None returns an error.

## Policies

None of its own. `Githook.Valid` reads the events of `workflow` (`workflow.GithookEvents`, `workflow.CommitMsg`).

## References

- `workflow` in `Event`: the name of the event of `githooks`; the githook never holds a `workflow.Workflow`.
