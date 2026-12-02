# Polix AI

<!-- Fixed structure, general context only.
Never add, remove, rename or reorder the # and ## headings of this file, nor add ### subsections.
Only the sections kept from an earlier AGENTS.md follow the last one, as they were.
Every section holds only bullets, one fact per item, with exact values.
Every item is a short summary on a single line of at most 120 characters, never wrapped; the detail belongs in docs/.
Only facts that rarely change: never versions, counts, lists that grow (modules, domains, services), states or dates.
When a fact would go stale with the next feature, write the convention that produces it, or leave it to docs/.
It describes how the project is; the rules on how to write its code go to the folder of rules (ai/rules/).
Under 100 lines.
Only the initialize skill, a human, or the rule skill removing the rules it migrates out of it changes this file.
Any other skill or agent reports the change it needs instead. -->

## Purpose

- Polix: engine that connects coding agents to the workflow and rules of a repository through their hooks.
- Ships as one static binary per system, with the plugin `polix` (skills, agents).
- This repository is governed by its own polix: `polix.yaml`, `ai/rules/` and the hooks of `.claude/settings.json`.

## Stack

- **Language**: Go.
- **Tooling**: just, golangci-lint and gofmt.
- **Install scripts**: sh and PowerShell.
- **CI**: GitHub Actions; releases published on GitHub Releases.

## Commands

- **Test**: `just test`.
- **Single test**: `just test -run <TestName>`.
- **Build**: `just build`.
- **Install**: `just install` (the binary the hooks run; rerun it after changing the engine).
- **Lint**: `golangci-lint run ./...`.
- **Format**: `gofmt -w .`.
- **Check**: `just check`.
- **Validate plugin**: `claude plugin validate plugins/polix`.
- **Release**: `just release <version>` (CI publishes it).

## Layout

- **ai/**: instructions for the AI only; without it the repository is a plain project.
- **ai/plans/**: one plan per file, written by the `spec` skill.
- **ai/reports/**: the reports of audits and reviews, one per file.
- **ai/rules/**: rules on how to write the code, one `yaml` file per topic.
- **ai/tasks/**: the backlog of tasks, one per file, written by the `task` skill.
- **cmd/**: the entry point of the binary.
- **docs/**: design, reference and recipes; `docs/architecture.md` describes the code layout.
- **examples/**: reference configuration for governed repositories and the reference module `examples/code/`.
- **internal/**: the engine: domains and use cases in `internal/app/`, technical libraries in `internal/platform/`.
- **plugins/**: the plugin `polix` and the Go package that embeds it in the binary.
- **scripts/**: release scripts.
- **templates/**: the templates embedded in the binary.
- **tests/**: architecture, install and end-to-end tests.
- **polix.yaml**: the workflow of the agents, enforced by polix through the hooks.
- **.claude/settings.json**: the Claude Code hooks that call polix.

## Testing

- **Unit**: Go testing, in `*_test.go` next to the file they test.
- **End to end**: Go testing, in `tests/<noun>/`.
- **Architecture**: Go testing, one `TestGOARCH<N>` per rule, in `tests/architecture/`.
- **Install scripts**: Go testing, in `tests/install/`.

## Rules

- The rules for the AI are in `ai/rules/*.yaml`.

## Documentation

- The documentation of the project is in docs/, not published as a website.
