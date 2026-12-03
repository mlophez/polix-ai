---
plan: <path of the plan, relative to the root of the repository>
task: <T3, or final>
round: <0 for the first pass, else its number in its task: 1, 2...>
status: open
date: <today as YYYY-MM-DD>
findings: {}  # FND-NN: noted, for the reviewer's; open, fixed or skipped, for one the builder fixes
---

<!--
Template of file of one build pass on a task or on final verification.
Replace every <...>, delete every comment of this template; section with nothing to hold: "None.".
-->

# <T3, or Final>, <round 0 as "first pass", else "iteration <N>">: <title of the task, or of the plan>

## Task

<Task status and evidence builder reports, one sentence per line, with its lines `Baseline:` and `Departure:`;
in a file of final: "None.".>

## Findings

### FND-01: <kind>, <where>

- **Source**: <verification | review | commit>
- **Kind**: <a verification area, a review severity and category, or the check that failed the commit>
- **Where**: <file:line, or the id of the plan it is about>
- **Repeats**: <the FND-NN of an earlier pass the report says it repeats, or none>
- **Fix by**: <auto or human, from the reviewer's triage; none for verification or commit>
- **Pros**: <what fixing gains, from the reviewer's triage; none for verification or commit>
- **Cons**: <cost of fixing or consequence of leaving it, from the reviewer's triage; none for verification or commit>

**Problem**

<What is wrong, with instances and evidence, as report says it.>

**Fix**

<What to change, as report says it.>

**Evidence**

<What builder did, fixed or skipped and why, with its lines `Departure:`; "None." while noted or open.>

## Acceptance

### AC-01

<Verification evidence for AC-01, as verifier reports it; only in a file of final.>
