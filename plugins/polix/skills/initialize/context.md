# <name of the project>

<!-- Fixed structure, general context only.
Never add, remove, rename or reorder the # and ## headings of this file, nor add ### subsections.
Only the sections kept from an earlier AGENTS.md follow the last one, as they were.
Every section holds only bullets, one fact per item, with exact values.
Every item is a short summary on a single line of at most 120 characters, never wrapped; the detail belongs in docs/.
Only facts that rarely change: never versions, counts, lists that grow (modules, domains, services), states or dates.
When a fact would go stale with the next feature, write the convention that produces it, or leave it to docs/.
It describes how the project is; the rules on how to write its code go to the folder of rules (<path>/rules/).
Under 100 lines.
Never remove the fixed lines below the title. -->

Only the initialize skill, a human or the rule skill (migrating rules out) changes this file.
Any other skill or agent reports the change it needs instead.

## Purpose

<!-- One to three items: what the project is, what it does and who uses it. -->

## Stack

<!-- One item per area (languages and frameworks, infrastructure, tooling, CI), as `- **<Area>**: <technologies>`.
Only the names of the technologies the project uses; versions, files, configuration, scripts and wiring belong in docs/.
Example: `- **Infrastructure**: Terraform and Terragrunt, on AWS.` -->

## Commands

<!-- One item per command, as ``- **<Action>**: `<command>` ``, plus its prerequisites (profile, variable) if any.
Commands run from the repository root unless they change folder.
Install, build, run, test, single test, lint, format, and any other the flow needs (e.g. apply, deploy). -->

## Layout

<!-- Keep the fixed items that apply: each folder of the AI when it exists.
<path> is the folder of the AI the project names, ai by default; write it in place of <path>.
Add one item per other top-level folder, in alphabetical order, as `- **<folder>/**: <what it holds>`.
Then one item per top-level file that configures the agents, such as a workflow, as `- **<file>**: <what it does>`. -->

- **<path>/**: instructions for the AI only; without it the repository is a plain project.
- **<path>/plans/**: one plan per file, written by the `spec` skill.
- **<path>/reports/**: the reports of audits and reviews, one per file.
- **<path>/rules/**: rules on how to write the code, one `yaml` file per topic.
- **<path>/tasks/**: the backlog of tasks, one per file, written by the `task` skill.

## Testing

<!-- One item per kind of test (unit, integration, e2e, policy...), as `- **<Kind>**: <framework>, in <folder>`.
Only the name of the framework and the folder; commands belong in `Commands`.
Fixtures, mocks, coverage, configuration and what each test checks belong in docs/.
Example: `- **Unit**: pytest, in tests/unit/.` -->

## Rules

<!-- Keep the item when the folder of rules exists, with its path (<path>/rules/); otherwise write `Not applicable.` -->

- The rules for the AI are in `<path>/rules/*.yaml`.

## Documentation

<!-- One or two items: where the documentation of the project lives and how it is published, if it is.
Example: `- The documentation of the project is in docs/, published as a website with Hugo and Docsy.` -->
