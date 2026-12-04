# Hook

## Concept

A hook is one call of an agent to polix: the agent behind it, the native name of its event and the neutral events it
carries (`Hook`). Each event is evaluated against the workflow step by step (`Evaluation`): the evaluation asks the
outside for one thing at a time (`Step`), learns the facts of the repository it needs (`Facts`) and keeps the outcomes
of the steps that acted (`Outcome`), until the answer is ready.

It measures and never judges: its conditions are questions about the repository, the event and the log of what polix
observed; judging the code is the job of the reviewer subagent. It is not the workflow (`workflow.Workflow`), which it
only reads, nor the log (`state.State`), whose records it only prepares (`Facts.Pending`).

## Language

- **Call**: one `Hook`, with one or several events; its answer is the merge of the answers of its events.
- **Step**: what the evaluation needs from the outside before going on; the zero `Step` is none, the answer is ready.
- **Fact**: something of the repository read once per call when a step asked for it, kept for the next events.
- **Epoch**: the number of runs carried out before a fact, since a run may rewrite files; hashes and contents are kept
  per epoch.
- **Journal**: the outcomes of the steps that acted on the event, in order, replayed on every new step.
- **Last event**: the event with no other after it in the call (`Remaining` 0), which writes the pending records.
- **Pending**: the records of the earlier events of the call, waiting for its end.
- **Blocked**: an earlier event of the call blocked, so the messages for the user are hidden.
- **PromptCall**: the call is the one of a prompt, with the skill it types; a block refuses the prompt.

## Invariants

- A call has a known agent and events polix evaluates: it reads `Agent` and `Events` (`agent.Agent.Valid`,
  `agent.Event.Valid`).
- An evaluation has the repository: it reads `Root` and `GitDir` ("an evaluation needs the root and the git directory
  of the repository").
- The events remaining are not negative: it reads `Remaining` ("the events remaining in the call cannot be negative").
- An evaluation has a valid event and valid facts: it reads `Event` and `Facts`.
- The epoch of the facts is not negative: it reads `Epoch` ("the epoch of the facts cannot be negative"); the log is
  valid (`state.State.Valid`) and every pending record can be appended (`state.Record.Writable`).
- A commit is valid when its diff is: it reads `Diff` (`diff.Diff.Valid`).
- A step asks for one thing at a time ("a step asks for one thing at a time"), its epoch is not negative ("the epoch
  of a step cannot be negative"), a search has its text: `Contains` and `Text` ("a search needs its text"), a
  comparison both trees: `Compare` and `Tree` ("a comparison needs both trees"), a restore its paths and tree:
  `Restore` and `Source` ("a restore needs its paths and the tree they come from"), a run a command: `Run` ("a run
  needs a command"), a lookup its names: `Programs` or `Variables` ("a lookup needs its names").
- An outcome has no invariant beyond its types: any output and error may come from a step.

The errors are plain texts joined with `errors.Join`; the domain declares no named error.

## Operations

- `Hook.Remaining(i)`: the number of events after the i-th one, 0 for the last or an i outside the events.
- `Hook.Folder(dir)`: the folder the repository is looked for from: `dir`, else the cwd of the first event, else "".
- `Evaluation.Last()`, `StateDir()`, `Fold()`, `Windows()`: whether the event is the last of the call, the folder of
  the state below the git directory, whether the file names of the system ignore case (darwin, windows), whether it
  runs on Windows.
- `Evaluation.KnowBranch`, `KnowHash`, `KnowChanged`, `KnowDiff`, `KnowCommit`, `KnowExists`, `KnowRules`, `KnowState`,
  `KnowIgnored`, `KnowReal`, `KnowForeign`, `KnowLink`, `KnowMissing`, `KnowUnset`, `KnowContent`, `KnowFound`, `KnowTreeDiff`, `KnowRefs`:
  return the copy that knows the fact; an error of the hash, the diff or the commit becomes a warning of the call.
- `Evaluation.Note(output, err)`: the copy with the outcome of the step that acted last appended to a copy of the
  journal.
- `Evaluation.Timed(took)`: the copy with the duration of the last outcome; unchanged without an outcome.
- `Evaluation.Running(running)`: the copy whose `Invalid` carries a hint to run polix update when the problems of the
  workflow may come from a newer polix; a `workflow.TooOldError` and a usable workflow stay as they are.
- `Facts.Carry(epoch)`: the facts the next event starts from, at the later epoch.
- `Facts.OfEvent(name)`: the facts for an event; the event prompt marks the call as a prompt call.
- `Facts.Answered(a, r)`: the facts after an event answered: the record joins the pending ones when it acts; a block
  marks the call blocked and drops the notified observations, and, in a prompt call (`PromptCall`), the warn actions of the record and the pending ones; the messages of an answer that does not block become
  warnings.
- `Facts.Written()`: the facts with no pending record.
- `Facts.Hash`, `Content`, `Found`, `Exists`, `Removed`, `TreeDiff`: the fact asked, with whether it is known.
- `Commit.Paths()`: the files the commit changed, in the order of its diff.
- `Step.None()`: whether the step asks for nothing.

The time comes as a parameter (`Started`, `Took`): the domain never reads the clock.

## Policies

- The hint of `Evaluation.Running` reads the problems of the workflow (`workflow.TooOldError`,
  `workflow.Problem.Known`, `workflow.File`).
- `Facts.Answered` merges an `agent.Answer` into the call and filters the `state.Record` of the event (`Acts`,
  `Unnotified`, and `WithoutActions` of the warn actions on a block of a prompt call).
- `RunBudget` bounds every run of a call; the timeout of the hook in the settings of the agent must be longer
  (`setup.HookTimeout`).

## References

- `agent.Agent` and `agent.Event` in `Hook` and `Evaluation`: the call and the event evaluated.
- `workflow.Workflow` in `Evaluation.Workflow`: the workflow evaluated.
- `diff.Diff` in `Facts.Diff` and `Commit.Diff`: the size of a change.
- `rule.Rule` in `Facts.Rules` and `rule.Run` in `Step.Check`: the rules and the invocation of their checks.
- `state.State` in `Facts.State` and `state.Record` in `Facts.Pending` and `Step.Append`: the log; `state.DirName` for
  `StateDir`.
