# State

## Concept

The state is the append-only log of polix: one file per session of the agent (`Session.File`), subagents included,
in the folder `polix/sessions` of the git directory, so it is never versioned. Each line is one `Record`: an event of
the agent, what polix did with it (its `Actions`, with their outcome and reason) and what polix noted by itself on it
(its `Observations`). The actions are the evidence of the process a change followed; the observations are the memory
of the session, which the queries read: the repeat of the verbs, the loop guard, the condition finished and the
subagents still running.

It is not a declaration of the agent: only polix writes it, from events it has seen, and a command the agent runs is
never observed. It is not the workflow either (`workflow.Workflow`), which says what to do; the state only remembers
what was done. Reading and writing the files, and the format of their lines, belong to the adapters.

## Language

- **Session**: the id of a session of the agent, which names the file of its log (`Session`).
- **Record**: one line of the log, an event line or a legacy line.
- **Action**: what an entry of polix.yaml, or a protection built into polix, did with an event, with its outcome.
- **Observation**: a fact polix notes by itself on an event, of one of the `Outcomes` (finished, passed, blocked,
  injected, started, notified, snapshot, watched, ended).
- **Legacy line**: a flat line an earlier polix wrote; kept as read, to be shown, and ignored by every query.
- **Query**: the selection of the observations of one outcome, by session, actor, event, branch, HEAD, key, line or
  hash.
- **Match**: an observation a query selected, with its record and its position among the observations (`Seq`).
- **Chain**: the blocks on a content and on the contents it came from through the runs of their events (`Before`).
- **Running**: the subagents of a session started and not yet finished nor ended.
- **Unknown hash**: the hash of a block on a stop whose content could not be hashed (`UnknownHash`).

## Invariants

- The count of skipped lines is not negative: `State.Valid` reads `Skipped`.
- A query selects an outcome of `Outcomes` and a line that is not negative: `Query.Valid` reads `Outcome` and `Line`.
- A record has a session, which names its file, and an event line has an action or an observation: `Record.Valid`
  reads `Session`, `Legacy`, `Actions` and `Observations`.
- A record to append is valid, is no legacy line, and its actions and observations are valid: `Record.Writable`
  reads `Legacy`, `Rule`, `Fact`, `Input`, `Actions` and `Observations`.
- An action names its verb and its outcome, with a line and a duration that are not negative: `Action.Valid` reads
  `Action`, `Outcome`, `Line` and `DurationMS`.
- An observation has a line that is not negative and a known outcome; a passed, blocked or snapshot one carries its
  hash; only a snapshot carries `Refs`, and only a blocked one carries `Before`: `Observation.Valid` reads `Line`,
  `Outcome`, `Hash`, `Refs` and `Before`.
- The position of a match is not negative: `Match.Valid` reads `Seq`.
- What the log loads is either a state or the error of its reading, never both, and the state is valid:
  `Loaded.Valid` reads `State` and `Err`.
- `Input.Valid` never fails: any text may come from the agent.

The errors are plain errors joined with `errors.Join`; the domain declares no error variables. A record read from the
log is kept even when it would not be writable, since a log may hold lines of a newer polix.

## Operations

- `Session.File()`: the base name of the file of the session, the id as it is when it is safe as a name, else its
  sha256 in hex; an error for an empty id.
- `State.Append(r)`: the copy of the state with `r` at the end; the error of `Record.Writable`, or of `State.Valid`.
- `State.Observed(q)`: the matches of the query, in file order; none for a query that is not valid.
- `State.Chain(q, also...)`: the matches of the query on `q.Hash`, on `also` or on a content that reached them through
  `Before`, in file order; none for a query that is not valid or without hash.
- `State.Latest(q)`: the last match of the query, and whether there is one.
- `State.Index(q)`: the position of the last match of the query, `-1` when there is none or the query is not valid.
- `State.Running(session)`: the started observations of the subagents still running in the session, in the order
  they started.
- `State.RunningOthers(session, id, kind)`: the subagents still running but the one of agent id `id` and type `kind`.
- `State.Loaded(err)`: what the log loads from the state and the error of its reading; an empty state with why when
  the reading failed or the state is not valid.
- `Loaded.Fail(err)`: the copy with an empty state and `err`.
- `Record.Unnotified()`: the copy without its notified observations, sharing no list with the record.
- `Record.WithoutActions(action)`: the copy without its actions named action, sharing no list with the record.
- `Record.Stamped(at)`: the copy with `at` as its time when it has none.
- `Record.Acts()`: whether the record has an action or an observation.
- `Observation.Chained(before)`: the copy carrying `Before` when it is a blocked observation on a known content and
  `before` is another known content; the observation as it is otherwise.
- `Match.EndedKey()` and `Match.Ended()`: the key of the ended observation of a started subagent, its type and its
  agent id, and back.

The time comes as a parameter (`Stamped`): the domain never reads the clock.

## Policies

- `State.Running` reads the events of the domain `workflow`: a started observation of `workflow.SubagentStart` opens a
  subagent, and one of `workflow.Start` whose key is not `SourceCompact` closes every one.

## References

- `workflow.SubagentStart` and `workflow.Start`: the names of the events, read from the records of the log by
  `Running`; the state holds no workflow nor any entry of it.
