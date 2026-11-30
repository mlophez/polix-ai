# Setup

## Concept

A setup is what an agent needs to run polix, from the binary: for the user, the plugin polix (its skills and, for
Claude Code, its agents) written to a local marketplace (`~/.polix/marketplace/`) and registered with each agent; for a
repository, the hooks that call `polix hook` in the hooks file of each agent, committed with the project, and the hooks
of git in its local configuration. `Setup` says where: the home of the user, the repository, the agents and the
version of the binary.

The domain also holds what install, uninstall or a refresh did (`Change`), what polix doctor observed and reports
(`Inspection`, `Finding`), the hooks and settings polix writes (`HookGroup`, `HookHandler`, `Setting`, `HooksFile`),
the parts a command asks for (`Parts`), the hooks of git (`GitHook`) and the plugin of the binary (`Plugin`).

It is not the reading nor the writing of the files, nor running the CLIs of the agents: that is the job of the
adapters. Everything here is pure and speaks in domain values.

## Language

- **Agent**: `claude` or `codex`.
- **Plugin**: the plugin polix embedded in the binary, with id `polix@polix`; **written** when its manifest is in the
  local marketplace, **current** when it is of the version of the binary.
- **Manifest version**: the version polix writes in the manifests: the release, or `0.0.0-dev+<hash>` for a
  development build.
- **Hooks file**: `.claude/settings.json` or `.codex/hooks.json` of the repository.
- **Parts**: the plugin (`Skills`), the hooks of the agents (`Hooks`) and the hooks of git (`GitHooks`); none asks for
  all.
- **Change**: one path with an action: created, updated, removed, registered, unregistered or todo (a command the user
  runs by hand).
- **Finding**: one line of the report of polix doctor, with a level (ok, warn, fail) and an area, in a section
  (Machine, Repository, Agents).
- **Duplicate**: a settings file of Claude Code other than the one of the repository that also registers the hooks, so
  each would run twice.

## Invariants

- Every agent of a setup is `claude` or `codex`, and it has a version: it reads `Agents` (`unknown agent %q`) and
  `Version` ("a setup needs the version of polix").
- A change names a path and one of `Actions`: it reads `Path` ("a change needs a path") and `Action` ("unknown action
  %q of a change of %s").
- A finding has a known level, an area and a message, and the area is known: it reads `Level`, `Area` and `Message`.
- An inspection has a valid setup, and where git lists the hooks it has the hooks it listed: it reads `Setup`,
  `ListsHooks` and `GitHooks`.
- A group of hooks has a handler and each is valid: it reads `Handlers`; a handler has a command: it reads `Command`.
- A hooks file that cannot be read or is not a hooks file holds no hooks; one that cannot be read sets no auto memory;
  the auto memory is empty, "true" or "false"; every group is valid: it reads `Hooks`, `ReadErr`, `Err` and
  `AutoMemory`.
- A setting has a key: it reads `Key`.
- A plugin has the version of the binary, and only a written one has a manifest: it reads `Version`, `Written` and
  `Manifest`.
- Parts combine freely: `Parts.Valid` never fails.

Named errors: `ErrCancelled`, a person that did not confirm an install or an uninstall; `ErrNoCLI`, the CLI of an
agent is not on the PATH. The other errors are texts of `Valid`.

## Operations

- `Setup.Defaulted(agents...)`, `For(agent)`: the setup for `agents` when it asks for none, and whether it includes
  an agent.
- `Setup.HooksFile`, `MarketplaceDir`, `PluginDir`, `PluginManifest`, `CodexConfigFile`, `ClaudeSettingsFiles`,
  `CodexHooksFiles`: the paths of the setup.
- `Setup.Duplicates(registered)`: the settings of Claude Code, other than the one of the repository, that register the
  hooks; none without Claude Code or a repository.
- `Setup.Hooks(agent)`: the groups of hooks polix registers by event: `polix hook <agent>` on every event, on the tools
  it governs (every tool on Codex, plus Skill on PreToolUse for Claude Code, PostToolUseFailure only for Claude Code),
  and `UpdateCommand` on startup, with `HookTimeout` and `StatusMessage`.
- `Setup.Settings(agent)`: the auto memory off (`AutoMemoryKey` false) for Claude Code; none for Codex.
- `Setup.Summary(verb, p)`: what install or uninstall is about to do with the parts, for the person to confirm.
- `Change.Todo()`, `Change.Removal()`: whether the change is a command to run by hand, or took something away.
- `Changes.Add(action, paths...)`, `Changes.Synced(created, updated, removed)`: a copy followed by the new changes;
  the error of an invalid change.
- `Finding.Section()`, `Text()`, `Problem()`, `Failure()`: the section of the report (git goes to Machine when it
  fails), the message with its fix, whether it is a warning or a failure, whether it is a failure.
- `Inspection.RuleProblems()`, `NewerHint()`: the problems of the rules with the checks that do not exist, and the
  hint to update polix.
- `HookHandler.Alone(matcher)`, `Polix()`, `Update()`, `Legacy()`: the group that runs the handler alone, and whether
  its command is one polix registers, the session start command, or one of an earlier build.
- `Parts.None()`, `Defaulted()`, `WithoutGitHooks()`, `OnlyGitHooks()`, `Repository()`.
- `GitHook.Name()`, `Command()`, `Key()`: `polix-<event>`, `polix githook <event>`, `git config hook.<name>`.
- `Plugin.Current()`, `Skills()`, `Agents()`, `ManifestVersion()`, `Description()`.

## Policies

- `Inspection.WorkflowProblems()`: the problems of polix.yaml (`workflow.InvalidError`), and whether they may come from
  a newer polix (`version.Problems.NeedsNewer`), never when the workflow requires one (`workflow.TooOldError`).
- `Inspection.BaseWarning()`: a warning when a rule has a check (`rule.Rule.HasCheck`) and no base branch exists.
- `HookTimeout` is the run budget of a call (`hook.RunBudget`) plus five minutes, so the agent never kills a gate.
- `Plugin.ManifestVersion` writes the release only when the version is one (`semver.IsRelease`).

## References

- `workflow.Workflow` in `Inspection.Workflow`, and `workflow.File` in `BaseWarning`.
- `rule.Rule` in `Inspection.Rules`; `Invalid` holds `rule.Loaded.Problems`.
- `hook.RunBudget` in `HookTimeout`.
- `version.Problems` in `WorkflowProblems`.
