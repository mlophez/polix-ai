# Agent

## Concept

The agent is the AI behind a hook call, Claude Code or Codex, together with the neutral event a hook call turns into
and the answer polix gives back. Every agent turns into the same `Event`, so the workflow is evaluated once for both.

It is not the format of the hooks of each agent: turning their input into an `Event` and an `Answer` into their
output are translations that live in the entry of the use case AnswerHook. It is not the workflow either: the names
of the events and what each one requires belong to `workflow`.

## Language

- **Agent**: the AI that calls the hook, by the name used in `polix hook <name>`: `claude` or `codex`.
- **Event**: what a hook call turns into, the same shape for every agent.
- **Actor**: who acts in the session: `session` (`ActorSession`) for the main session, else the type of the subagent.
- **Subagent in flight**: a subagent the agent lists as still running on a stop, by its id or its type.
- **Answer**: what polix gives back to one or more events: a block with its reasons, contexts and warnings.
- **Refuse**: block the action, giving the model the reason.
- **Inform**: inject a text into the session.
- **Warn**: show a message to the user without blocking.
- **Locate**: place the edited path of an event inside or outside the repository.
- **Exit code**: `ExitOK` (0) lets the action go on, `ExitBlock` (2) blocks it and gives stderr to the model.

## Invariants

- An agent is one polix knows: it reads `Name`, `claude` or `codex` (`unknown agent %q (claude, codex)`).
- An answer that blocks has a reason: it reads `Block` and `Reasons` (`a block needs a reason`).
- An event is a neutral event of the workflow: it reads `Name` against `workflow.Events` (`unknown event %q`).
- An event has its agent: it reads `Agent` (`an event needs its agent`).
- Only an edit with its path is derived from a command: it reads `ByCommand`, `Name` and `Path`
  (`only an edit with its path is derived from a command`).
- What an event says of the command it derives from comes only on a `pre_edit` made by a command: it reads `Snapshot`,
  `Removed`, `BlocksOnly`, `Left`, `CommandKey`, `ByCommand` and `Name`
  (`only a pre_edit derived from a command has its snapshot, removal, limit and content`).
- The epoch of the content a command left is not negative: it reads `Left`
  (`the epoch of the content a command left cannot be negative`).
- Only a post_command is watched: it reads `Watched` and `Name` (`only a post_command is watched`).
- The main session has no agent id: it reads `AgentID` and `Actor` (`the main session has no agent id`).
- Only a start has a source: it reads `Source` and `Name` (`only a start has a source`).
- A skill event has the name of its skill, and only it has one: it reads `Name` and `Skill`
  (`a skill needs its name, and only a skill has one`).
- Only a stop or a subagent stop lists the subagents in flight: it reads `InFlightKnown` and `Name`
  (`only a stop lists the subagents in flight`).
- Subagents in flight come with the list known: it reads `InFlight` and `InFlightKnown`
  (`subagents in flight need the list known`).
- A subagent in flight has its id or its type: it reads `ID` and `Type`
  (`a subagent in flight needs its id or its type`).

The types are plain values with `Valid`: the operations do not call it, so the caller validates an `Event` or an
`Answer` before evaluating or giving it.

## Operations

- `Answer.Refuse(reason)`: returns the copy blocked, with `reason` after the reasons it had.
- `Answer.Inform(text)`: returns the copy with `text` after the contexts it had.
- `Answer.Warn(warning)`: returns the copy with `warning` after the warnings it had.
- `Answer.Merge(o)`: returns the copy with `o` added: blocked when either blocks, and the reasons, contexts and
  warnings of `o` appended without repeating a text it already has.
- `Event.Edits()`: reports whether the event is `pre_edit` or `post_edit`.
- `Event.Watch()`: returns the copy flagged `Watched`, so only the entries of the `post_command` are left.
- `Event.Locate(rel, inside)`: returns the copy with `Outside` set, `AbsPath` cleaned to the native form of the
  system, and `Path` set to `rel` when inside.

None returns an error.

## Policies

None of its own beyond `Event.Valid`, which reads the events of `workflow` (`workflow.Events`, `workflow.Start`,
`workflow.Skill`, `workflow.Stop`, `workflow.SubagentStop`) and `Event.Edits`, which reads `workflow.PreEdit` and
`workflow.PostEdit`.

## References

- `workflow`: the names of the neutral events, in `Event.Name` and in its validation; the agent never holds a
  `workflow.Workflow`.
