---
name: doctor
description: >
  Diagnoses and fixes the setup of polix on this machine and repository: binary, PATH, hooks, plugin, workflow, rules.
  It runs only when the user asks for it.
user-invocable: true
disable-model-invocation: true
---

# Fixing polix

Find why polix does not apply as expected; fix it with user.

## Output

- **Fixed**: each problem fixed and how.
- **Pending**: problems left and what user must do for each, or "none".

## Limits

- Apply only fixes user approves; propose commands that install or update before running them.

## How to operate

Copy this checklist and track your progress:

```text
Doctor progress:
- [ ] Step 1: Run `polix doctor` from repository root; polix missing: propose `Installing polix`.
- [ ] Step 2: Explain each `warn` and `fail` line in one sentence, propose its fix (see `Fixes`).
  Line `→` below a `warn` or `fail` line: fix polix suggests for it.
- [ ] Step 3: Apply fixes user approves.
- [ ] Step 4: Run `polix doctor` again until it reports no `fail`.
```

## References

### Fixes

- **binary**: polix cannot find own executable: install again (see `Installing polix`).
- **git** and **repo**: `git` must be on `PATH`.
  Outside repository only machine checks apply: run `polix doctor` from its root.
- **version**: `polix update` installs latest release; development build needs `polix update --version <v>`.
- **path**: binary folder not on `PATH` hooks use.
  Add it in shell profile (`~/.local/bin` on macOS and Linux), or reinstall on Windows.
  Windows installer adds `%LOCALAPPDATA%\Programs\polix` to user `PATH`; then restart agent.
- **plugin**: `polix install --skills` writes this plugin to `~/.polix/marketplace/` and registers it with each agent.
  New or changed plugin applies next session, or after `/reload-plugins` in Claude Code.
- **hooks**: `polix install` registers Claude Code hooks in repository `.claude/settings.json`.
  Registered twice: remove `polix ...` hooks of one file: each hook would run twice.
  `SessionStart` does not run `polix update --hook`, or runs command of earlier polix: run `polix install`.
- **githooks**: git runs `githooks` of `polix.yaml` only from git 2.54: update git, then run `polix install`.
  Git disables polix hook (`hook.polix-pre-commit.enabled false`): remove that setting.
- **memory**: polix keeps Claude Code auto memory off; `polix install` turns it off in repository.
  `CLAUDE_CODE_DISABLE_AUTO_MEMORY` is `0`: unset it; `.claude/settings.local.json` sets `autoMemoryEnabled`:
  remove it.
- **requirements**: program `requirements` of `polix.yaml` lists not on `PATH` hooks use, or environment variable it
  lists undefined or empty.
  Propose how to install program or set variable; do it only with user approval.
- **codex**: Codex support not implemented and untested.
  Check appears only when polix set up for Codex with `polix install --agent codex`.
  Codex skips new or changed hooks until user trusts them with `/hooks`.
- **workflow** and **rules**: fix problems `polix config check` prints.
  Polix skills `workflow` and `rule` know their formats.
  `polix.yaml` requires newer polix: run `polix update`, leave `polix.yaml` alone.
  Unknown option may belong to newer polix: run `polix update`, check again before removing it.
  Among them, `polix config check` reports `rules.run` runner with empty argv or empty glob.
  It also reports `{files}` or `{dirs}` inside longer argument, and unknown placeholder.
  Fix runners with skill `workflow`.
  Check no runner matches must be executable, or on Windows have its interpreter.
  Otherwise add runner for its kind of file or fix file.
- **state**: folder `<git-dir>/polix/` must be writable; never edit by hand, read it with `polix log`.

### Installing polix

On macOS and Linux, also on Windows with Git Bash:

```sh
curl -fsSL https://github.com/mlophez/polix-ai/releases/latest/download/install.sh | sh
```

On Windows, with PowerShell:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://github.com/mlophez/polix-ai/releases/latest/download/install.ps1 | iex"
```

Both install binary and run `polix install --skills`.
Then `polix install` in repository registers its hooks; user restarts agent.
