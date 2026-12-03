# Review of <change>

<Date as YYYY-MM-DD.
Base: `git rev-parse --short HEAD`, branch, and whether working tree had uncommitted changes.
Files or range reviewed.>

## Verdict

<approved, approved with comments or changes requested.>

## Triage

<Subagent triage table, as it is; "none" without findings:

| # | Severity | Where | Evidence | Fix by | Pros of fixing | Cons of fixing, or consequence of leaving it |
| --- | --- | --- | --- | --- | --- | --- |
| F<n> | <severity> | `<file:line>` | <code or rule id> | <auto or human> | <gain> | <cost, risk or consequence> |>

## Findings

<One per root cause, sorted by severity:
- F<n>, <severity>, <category>, `<file:line>`: <what is wrong>.
  Instances: <each other path to the same root cause, with its `file:line` or case, or "none">.
  Evidence: <the code at `file:line`, or the rule id for a rule finding>.
  Fix: <the direction of the fix>.>

## Held

<Ids of rules checked that apply to changed files and that change follows.>

## Pending

<What could not be reviewed and why.>
