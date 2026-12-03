# <name of the project>

<!-- Fixed structure, general context only.
Never add, remove, rename or reorder # and ## headings of this file, nor add ### subsections.
Only sections kept from earlier AGENTS.md follow last one, as they were.
Each section: only bullets, one fact per item, exact values.
Each item: short summary on single line of at most 120 characters, never wrapped; detail belongs in docs/.
Only facts that rarely change: never versions, counts, lists that grow (modules, domains, services), states or dates.
Fact would go stale with next feature: write convention that produces it, or leave it to docs/.
Describes how project is; rules on how to write its code go to rules folder (<path>/rules/).
Under 100 lines. -->

## Purpose

<!-- One to three items: what project is, what it does, who uses it. -->

## Stack

<!-- One item per area (languages and frameworks, infrastructure, tooling, CI), as `- **<Area>**: <technologies>`.
Only names of technologies project uses; versions, files, configuration, scripts and wiring belong in docs/.
Example: `- **Infrastructure**: Terraform and Terragrunt, on AWS.` -->

## Commands

<!-- One item per command, as ``- **<Action>**: `<command>` ``, plus prerequisites (profile, variable) if any.
Commands run from repository root unless they change folder.
Install, build, run, test, single test, lint, format, and any other flow needs (e.g. apply, deploy). -->

## Layout

<!-- Keep fixed items that apply: each AI folder that exists.
<path>: AI folder project names, ai by default; write it in place of <path>.
Add one item per other top-level folder, alphabetical, as `- **<folder>/**: <what it holds>`.
Then one item per top-level file that configures agents, such as workflow, as `- **<file>**: <what it does>`. -->

- **<path>/**: instructions for the AI only; without it the repository is a plain project.
- **<path>/plans/**: one plan per file, written by the `spec` skill.
- **<path>/reports/**: the reports of audits and reviews, one per file.
- **<path>/rules/**: rules on how to write the code, one `yaml` file per topic.
- **<path>/tasks/**: the backlog of tasks, one per file, written by the `task` skill.

## Testing

<!-- One item per kind of test (unit, integration, e2e, policy...), as `- **<Kind>**: <framework>, in <folder>`.
Only framework name and folder; commands belong in `Commands`.
Fixtures, mocks, coverage, configuration and what each test checks belong in docs/.
Example: `- **Unit**: pytest, in tests/unit/.` -->

## Rules

<!-- Rules folder exists: keep item, with its path (<path>/rules/); otherwise write `Not applicable.` -->

- The rules for the AI are in `<path>/rules/*.yaml`.

## Documentation

<!-- One or two items: where project documentation lives and how it is published, if it is.
Example: `- The documentation of the project is in docs/, published as a website with Hugo and Docsy.` -->
