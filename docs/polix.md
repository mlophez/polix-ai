# polix

A deterministic harness for AI agents: one `polix.yaml` decides what the agent may not touch, what must pass and
what runs at every step.

`polix` is the engine that connects Claude Code to the workflow and the rules of a repository through its hooks.
It is a Go module of its own (`github.com/mlophez/polix-ai`), shipped as one static binary per operating system, so
it runs on every hook call in milliseconds. Claude Code is the supported agent; Codex support is not implemented
(see [Known limits](#known-limits)).

polix is 0.x: `polix.yaml` is `version: 1`, and a 0.x release may still change its format: `requires:` lets a
repository pin the oldest polix that knows every option it uses.

## Layers

- `AGENTS.md`: what the project is (facts).
- `ai/rules/*.yaml` (the folder `rules/` below `path` of polix.yaml): how the code must be. Every rule declares `id`,
  `kind`, `subject`, `description`, `scope` and `deterministic`, and `check` exactly when `deterministic` is true;
  polix requires them all, and any other key is kept and ignored. `kind` is one of `layout`, `dependency`,
  `declaration`, `naming`, `purity`, `data`, `flow`, `metric`, `testing`, `docs`, `convention` or `unknown` (valid
  for polix, always pending for the skill `rule`), case sensitive; `subject` is free text, the part of the code the
  rule applies to; `scope` is a non-empty list of globs, `["**"]` for the whole project. `retired.yaml` is no longer read: delete it, the ids of a deleted rule are free.
- `polix.yaml`: what happens on each event of a session, and on every commit: what is blocked, what runs and what
  is injected. It has three sections: `guardrails:`, the basics every project wants from the first minute, each a
  short list: first the protections (files no agent writes, branches nobody commits on, commands no agent runs), then
  the lifecycle shortcuts, the basic runs of each moment of the work (a command on every session start, a formatter
  after each edit and before staging, the checks before the agent ends its turn and on every commit); and `on:`,
  where the team orchestrates its flow (the review subagents, the builder, the plan, the ticket) as entries per
  event. The files and the commands of `guardrails:` are protections of the engine, applied before the entries; its
  other shortcuts expand into entries of `on:` or of `githooks:` (see [Guardrails](#guardrails)); and `githooks:`,
  the gates git itself runs on every commit, whoever makes it, apart from the events of the AI (see
  [The gates of git: githooks](#the-gates-of-git-githooks)).
- `polix`: the same binary in every repository; it reads the three and answers the hooks.

The human writes the three files; polix only enforces them.
It measures and never judges: conditions are facts of the repository, the event and what polix observed by itself,
and judging the code stays with the `reviewer` subagent.

## Commands

```bash
polix hook claude          # entry point of the Claude Code hooks (event on stdin)
polix hook codex           # entry point of the Codex hooks (not implemented)
polix githook pre-commit   # entry point of the hooks of git (pre-commit, commit-msg <file>): the githooks of
                           # polix.yaml, on every commit, whoever makes it; git runs it, people do not
polix config check         # validate polix.yaml (the rules are validated by polix rules check)
                           # (a file, as examples/polix.yaml, is validated in place of polix.yaml)
polix config fmt           # format polix.yaml in place: keys in the order of the reference, comments kept,
                           # one blank line between two entries of an event or items of a shortcut
                           # (--check only tells whether it is formatted, exiting with 1 when not; a file,
                           # as examples/polix.yaml, is formatted instead, without a repository nor --dir)
polix rules check          # validate the rules of rules/ below path and their format (as rules fmt --check)
polix rules check --run    # then run the checks of every deterministic rule too (for CI)
polix rules check --run --changed  # only the rules whose scope matches the files changed by the branch
                             # (--changed needs --run; --base BRANCH, default the closest of base_branch in polix.yaml, else main;
                             # it fails when no base exists, locally or on origin)
polix rules fmt            # format every rules file of rules/ below path in place
                           # (--check only tells whether they are formatted, exiting with 1 when not)
polix graph                # print the workflow as a Mermaid diagram
polix log                  # print the last session of the state log as a table, one block per event
                           # (-n counts sessions, 1 by default and 1 or more; --all for every session;
                           # --session ID for the one whose id is ID or starts with it; --json prints only the
                           # lines as they are in the files)
polix risk                 # print the lines, files and risk score of the uncommitted change, file by file
                           # (--changed GLOB, repeatable; --commit REV for the changes of one commit)
polix doctor               # check that this machine and repository are ready (--hook, --offline)
polix install              # plugin for the user, hooks of the agents and of git for the repository
                           # (--skills, --hooks, --githooks for only those parts; --agent, default claude)
polix uninstall            # remove what install wrote (--skills, --hooks, --githooks, --agent)
polix update               # replace the binary with the latest release and refresh the plugin
                           # (--check, --version V, --hook)
polix version
```

`polix rules check --run --changed` compares the branch with the branch it merges into, `--base`, else the candidates
of `base_branch` in `polix.yaml`, else `main`. Each candidate is tried as a local branch and then as `origin/<branch>`, and among
those that exist the one whose merge base is closest to HEAD wins, so a feature forked from `dev` compares with
`dev` when `base_branch: [main, dev]`. When none exists the command fails naming them, and `polix doctor` warns
about it when a deterministic rule has a check. In GitHub Actions, run it with
`--base="${{ github.base_ref }}"` after a checkout with `fetch-depth: 0`: outside a pull request `base_ref` is
empty, and an empty `--base` falls back to `base_branch`. On a push to a branch of `base_branch` itself, such as
`main`, the branch is its own base and `--changed` checks nothing: run `polix rules check --run` without it there. The
hooks never use `base_branch`.

`polix rules check` reads `polix.yaml` and then the rules of `rules/` below its `path` before running anything, and stops
without running a check when a file of the folder is not formatted as `polix rules fmt` leaves it
(`<file> is not formatted: run polix rules fmt`, exiting with 1), when a file of the folder of rules cannot be read or parsed, when a rule is not valid (no id, no description, no `kind` or one outside the list, no `subject`, no or an empty
`scope`, no `deterministic`, `deterministic: true` without a `check`, a `check` on a rule that is not
`deterministic`, or a `check` given as an absolute path; the first problem of the first invalid rule is printed as
`<file>: rule <id> <problem>`), when two rules share an id
(`<file> <id>: id repeated, also in <other file>`), when the folder holds a `retired.yaml`
(`<path> is no longer read: delete it, its ids are free`, before any other problem), when `polix.yaml` cannot be read or
parsed or requires a newer polix (without the file it uses the defaults), when a runner of `rules.run` is not
valid, and when `--base` is given without `--changed`. The other problems of a `polix.yaml` that parses are left
to `polix config check`. The hint to set `base_branch` or pass
`--base` only comes when no base branch exists. Each check runs from the root, with 5 minutes to finish, through
the first runner of `rules.run` whose glob matches its file, or else as a program (see `rules.run` below); it
prints each failure with the last 15 lines of its output, then `<n> checks, <m> failed`, and exits with 1 when a
check failed.

`polix rules fmt` formats every `*.yaml` of the folder `rules/` below `path` (`ai/rules` by default) in place,
with the layout of `polix config fmt`: two spaces of indentation, flow collections on one
line, the comments and the blank lines kept, and the anchors and aliases of the values where they are written (an
anchored block collection has its anchor alone at the end of the line of its key or of its dash). `rules` goes
first, the keys of each rule follow `id`, `kind`, `subject`, `description`, `scope`, `deterministic` and `check`, with any
other key after them in its order, and the rules never move. Exactly one blank line separates two rules, above the comments of the later one (two rules written in flow
style on one line each, as `- { id: X-1, description: "One.", deterministic: false }`, without comments above or
below them, stay together), and none follows `rules:`;
a rule that ends in a block scalar with `+` (`|+`, `>+`) keeps its own blank lines, which belong to the scalar.
It prints `ok: formatted <file>` for each file it writes, or `ok: the rules are formatted` when none changes; with
`--check` it writes nothing, prints `<file> is not formatted: run polix rules fmt` to stderr for each file that
would change and exits with 1. It is all or nothing: when a file cannot be formatted (not YAML, an anchor or alias in
front of a key, an anchor on the whole document, an anchor name defined twice, a merge key (`<<`) that uses an anchor or alias, an alias that the order of the keys
would put above its anchor), it prints `<file>: <problem>` and writes no file at all, and so it does, with or
without `--check`, when two rules share an id, printing
`<file> <id>: id repeated, also in <other file>`, and when a file is YAML but does not decode as rules (a `scope`
that is not a list), printing the error of the loader of the rules, since it cannot rule out a repeated id then.
A missing folder, or one without `*.yaml`, prints
`ok: no rules to format in <dir>`. It stops before reading any rules file when `polix.yaml` cannot be read or
parsed or requires a newer polix, and when `path` is absolute, the root, outside the root or a glob; the other
problems of `polix.yaml` are left to `polix config check`.

`polix risk` prints what the conditions `changed_lines`, `changed_files` and `risk_score` would compare (see
[Measures of the change](#measures-of-the-change)): what was measured, the three totals, and one line per file with
its added and deleted lines, its weight and its share of the risk score, the highest first. `--changed` narrows the
measure as the condition `changed` does, so `polix risk --changed '*.go'` shows the numbers of a gate scoped to the
Go files. `--commit <rev>` measures the changes a commit introduced instead (against its first parent, a root commit
against the empty tree), with the weights of the current `polix.yaml`, to calibrate thresholds and weights on the
history:

```bash
for c in $(git log --format=%h -20); do polix risk --commit "$c" --changed '*.go' | head -4; done
```

It fails, exiting with 1, outside a repository, with a `polix.yaml` that does not parse or is not valid, with a
revision that is not a commit, or when git fails.

The repository commands, `doctor`, `install` and `uninstall` take `--dir <repo>` (`-C`; default: the working
directory, or the `cwd` of the hook input).
The CLI is built with cobra and fang: `polix --help` and `polix <command> --help` give styled help, and
`polix completion <bash|zsh|fish|powershell>` the completions of the shell.
The output for people is styled with lipgloss on a terminal and plain text in a pipe, CI or with `NO_COLOR`; the
output of `polix hook` is never styled, since the agents read it.

Recipes: `just test`, `just build` (to `build/polix`), `just install` (`go install`, so the hooks find
`polix` on the `PATH`), `just dist <version>` (the assets of a release, in `dist/`) and `just release <version>`.

## Install, update and release

Polix runs on Linux, macOS and Windows, on amd64 and arm64. It is published as GitHub Releases of
`mlophez/polix-ai`: each release holds one raw binary per platform (`polix_<os>_<arch>`, `.exe` on Windows),
`install.sh`, `install.ps1` and `checksums.txt` with the SHA-256 of all of them.

macOS and Linux:

```bash
curl -fsSL https://github.com/mlophez/polix-ai/releases/latest/download/install.sh | sh
```

Windows, from PowerShell (Windows PowerShell 5.1 or PowerShell 7) or from cmd:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://github.com/mlophez/polix-ai/releases/latest/download/install.ps1 | iex"
```

On Windows, `install.sh` from Git Bash also works: it checks and runs the `install.ps1` of the same release, so a
machine gets the same install wherever it starts from.

Both scripts check the binary against `checksums.txt` before installing it and accept `POLIX_VERSION=0.2.0` to
pin a version and `POLIX_INSTALL_DIR` to change the folder:

- macOS and Linux: `~/.local/bin`; the script warns when it is not on the `PATH`.
- Windows: `%LOCALAPPDATA%\Programs\polix`, added to the user `PATH` (`POLIX_NO_MODIFY_PATH=1` leaves it alone),
  which every shell and Claude Code see once restarted. Installing over a running `polix.exe` moves it aside
  first, since Windows cannot overwrite a running binary.

With Go, `go install github.com/mlophez/polix-ai/cmd/polix@latest` also works on every system and reports its
version.

`examples/AGENTS-polix.md` is the fragment to paste into the `AGENTS.md` or `CLAUDE.md` of a governed
repository: it tells the agent to propose the install command of the system of the user, and to run it only
with their approval, when polix is missing.

Both scripts then run `polix install --user --yes` (`--user`, hidden as `--skills`, since `POLIX_VERSION` may
install a release without `--skills`), which installs the plugin of the user for Claude Code (see
below) and no hooks: they belong to each repository. `POLIX_NO_SETUP=1` skips it.

`polix update` downloads the latest release (or `--version V`, older ones included), checks it against
`checksums.txt` and replaces the running binary atomically: on macOS and Linux a hook that starts meanwhile runs
the old binary or the new one, never half of it. On Windows the running `polix.exe` is moved aside and the new one
renamed in its place: between the two renames there is a short moment without `polix.exe`, and a hook that starts
then fails as a non blocking error, so that one call is not governed.
`--check` only reports whether a newer release exists; with `--version V` it says whether `V` is newer than the
running binary, the same or older (a downgrade). Neither downloads anything. A development build (`dev`) is only replaced with `--version`, and
`POLIX_NO_UPDATE=1` disables updates where the version is pinned by other means.
`--hook` is the mode of the session start hook: at most one check an hour (cached in the user cache folder), five
seconds to reach GitHub, never fails, prints one line only when it updated and ends with `polix doctor --hook` run
by the binary it leaves. The time of a check is saved only once the binary is the latest. The hook checks at once,
without waiting for the hour, when the cache already knows a newer release (a `polix doctor` or `--check` saw it)
or when this binary rejects the `polix.yaml` of the repository in a way a newer polix may not (it `requires` one,
names something this one does not know or has a later `version`). An update that fails (no network, a download
cut, a folder it cannot write, which it tests before downloading) is retried 15 minutes later, not at every
session start. `POLIX_NO_UPDATE=1` skips the update and the refresh of the plugin in the hook, not the doctor; it
is also what keeps an older version installed with `--version`, which the hook would otherwise update again.
Every release must keep what earlier releases rely on to update into it, since their update code is frozen in
the binaries of the users: the assets `polix_<os>_<arch>` (`.exe` on Windows) and `checksums.txt` in the format of
`sha256sum`, the redirect of `releases/latest` to `releases/tag/v<version>`, the cache `update.json`, and the
commands an old binary runs with the new one after replacing it: `__refresh --quiet`, `__refresh --hooks`,
`doctor --hook` and `install --user --yes --quiet` (`TestCommandsTheUpdateRuns` keeps them): `--user` stays,
hidden, as `--skills`, which releases up to 0.6 lack, so `polix update --version` to one of them still refreshes its
plugin. A tag with a
prerelease (`v0.2.0-rc1`) is published as a GitHub prerelease, which `releases/latest` never points to.
Only releases update themselves: a development build (`just install`, or `go install` of a commit) never does, so
the machines that try polix install it with `install.sh` or `install.ps1`.
After the binary, `update` refreshes the plugin: when it replaced the binary, the new one does it, since the plugin
is embedded in it. A person who runs `polix update` also gets the plugin of the user installed when it is missing,
and the hooks of polix rewritten in the repository of the working directory when it registers them, with the auto
memory of Claude Code turned off in the same `.claude/settings.json` (`"autoMemoryEnabled": false`, as `polix
install` writes it), so the repositories polix already governs get it without a new install; settings that do not
register polix are not touched. The session start hook only refreshes the plugin already installed: it never
installs anything new nor touches the files of the repository.

`polix doctor` checks the version against the latest release, that the `PATH` the hooks use runs this binary, git,
`polix.yaml`, the programs of its `requirements` (a warning per missing one, see [Requirements](#requirements)),
the rules and that their checks exist and are executable (on Windows, that their interpreter is found;
a check that a runner of `rules.run` runs skips both, since its runner runs it), the hooks of Claude Code (project,
local and user settings: every event, every governed tool in the matchers, a timeout above the run budget, and never
twice), the auto memory of Claude Code (area `memory`, only in a repository whose settings of Claude Code register
polix and can all be read: `auto memory of Claude Code is off`, or a warning naming what turns it on, decided as
Claude Code does, the first that sets it wins: the variable `CLAUDE_CODE_DISABLE_AUTO_MEMORY`, `1` off and `0` on,
any other value nothing, then `autoMemoryEnabled` of `.claude/settings.local.json`, of `.claude/settings.json` and
of the settings of the user, a value that is not a boolean setting nothing; on without any of them. The warning
asks to unset the variable, to remove the key from the local settings, or to run `polix install`, and never fails
the doctor; the managed settings of Claude Code are not read), the plugin of the user (its version against the
binary and, except in `--hook`, that Claude Code has it
installed and enabled), the hooks and the plugin of Codex only when polix is registered for it (a Codex hooks file
of the project or the user that runs polix, or the plugin enabled in `~/.codex/config.toml`, as
`polix install --agent codex` leaves them; its OK line says Codex support is not implemented and untested, and a
Codex never set up for polix gets no line), and that the state can be written. It also
warns when `SessionStart` does not run `polix update --hook`, or runs the command of an earlier build, which `polix
install` replaces, and when `PostToolUseFailure` or `SubagentStart` does not run polix, as in the settings of an
earlier build: only the feedback of failed commands, or the context at the start of subagents, is lost, and `polix
install` adds them.

The report starts with the header `polix doctor · polix <version>` and groups the checks into the sections Machine
(binary, version, path, and git when it fails), Repository (titled with the root of the repository, when there is
one) and Agents (hooks, memory, plugin and codex), leaving out a section without checks. Each line shows the level,
the area, padded to the longest, and the message; a warning or failure that tells what to do shows it on its own
line below, after `→`. A count line, `<n> ok · <n> warn · <n> fail`, ends it. Written to a pipe, a file, CI or with
`NO_COLOR`, the levels are the words `ok`, `warn` and `fail`, with no color codes and no wrapped lines; in a color
terminal they are the symbols `✓`, `!` and `✗` in color, and a long message or fix wraps at the width of the
terminal, indented under its column, when the width is known. It exits 1 on any failure. `--hook` prints nothing when everything is fine
and never fails; otherwise it prints the problems, which Claude Code adds to the context of the session, so the
agent tells the user and offers to fix them. It does not use the network: it compares with the latest release the
last `polix update` or `polix doctor` saw.

To publish a release, from a clean `main`: `just release 0.2.0`. It runs the tests, tags `v0.2.0` and pushes
the tag. `.github/workflows/release.yml` then runs the tests on Linux, macOS and Windows (`ci.yml`, which also
runs on every push and pull request), builds the assets with `scripts/dist.sh`, creates the GitHub release, and
finally installs it on the three systems with the documented commands (`install.sh`; on Windows `install.ps1`
under Windows PowerShell 5.1 and `install.sh` through Git Bash), checking the installed version.
The tests of `install.ps1` run with every PowerShell found, so on the Windows runners under 5.1 and 7.
The Justfile recipes use `sh`: on Windows, run them from Git Bash.

## How a hook call is answered

The use case `AnswerHook`, `internal/app/hook/features/answer` (layout in `docs/architecture.md`) answers it:

1. The entry of the use case turns the JSON of stdin into neutral events (`internal/app/agent`) through the format
   of the agent, `claude` (Claude Code) or `codex` (Codex support is not implemented, see
   [Known limits](#known-limits)).
   An edit becomes one `pre_edit` or `post_edit` per path; a command line also produces `pre_commit` when one of
   its commands, nested ones included, is a `git commit` once normalized (`git -C x commit`, `sudo git commit`,
   `bash -c "git commit -m x"`), but not for the text of a commit in quotes (`echo "git commit"`); a line the bash
   parser rejects is decided by a regular expression instead, which also counts such a text. After a command ran,
   the line also produces `post_commit` right after its `post_command` when it ended with exit code 0 and a `git
   commit` of it decides that code (alone, last, or followed by `&&`, as the condition `exit` reads it), so a failed
   command (`PostToolUseFailure`) or `git commit -m x; echo done` gives none. The `SubagentStart`
   of either agent becomes `subagent_start`, with the type of the subagent as
   actor. A `PreToolUse` of the tool `Skill` of Claude Code becomes `skill`, with the name of `tool_input.skill`
   as it came; a `UserPromptSubmit` whose prompt has the shape of a typed skill becomes `prompt` and, right
   after it, `skill` (see [Events](#events)).
2. The logic of AnswerHook (`internal/app/hook/features/answer`) applies the [protections](#protections): the built-in protection of the
   state, then `guardrails.protected_files` and `guardrails.forbidden_commands`; then the entries of the event in
   order. Around a command, when the workflow watches the edits, it records the content before it runs and, after
   it, evaluates the files it changed as edits in the same call, before the entries of `post_command`, and puts back
   those a `block` refuses (see [Files a command changed](#files-a-command-changed)).
3. The format of the agent renders the answer: exit 2 with the reasons on stderr to block, or exit 0 with one JSON
   object on stdout, `hookSpecificOutput.additionalContext` to inject context and `systemMessage` for the messages
   for the user, each as `polix: <message>`.
   Each field is written only when it has something and the native event accepts it: Codex fails a hook on a field
   it does not accept. The messages for the user (the notices of the verb `notify`, a log that cannot be read, an
   unknown content hash, the loop guard letting the agent stop) never go to stderr nor reach the agent. Neither agent reads the output of a blocked event but its reasons, so
   a blocked event shows them to nobody: each one is logged as a `skip` decision of the action `message` that says
   it was not shown. The events of one call (an edit of several paths, a command and its commit) give one answer, so
   a block of any of them hides the messages of all, and those are logged the same way.

Edits outside the repository (scratchpad, memory, another repository) are not part of the change: the entries do
not apply to them. Edits of files git ignores are: a plan, a build output or a local `.env` fires the entries that
hold for it, `format_on_edit` among them, and an entry that must leave them out says it with `not` and `path`. The
built-in protection applies to both, and `protected_files` to the edits of files git ignores.
Likewise a commit in another repository, as `git -C ../other commit`, skips the entries of `pre_commit` and of
`post_commit`, while
`protected_files` and `forbidden_commands` still apply to it. polix takes a commit as one of another repository
only through a strict allowlist: every command of the line is `git [-C <folder>]... add|commit ...`, with no
other option, alias, wrapper or variable. On the line parsed as bash, no command is nested (in a subshell, a
substitution or a `bash -c`), has a redirection or a word that bash expands (`$`, a substitution, a glob, a brace,
`~`), while a comment is no word (`git -C ../other commit -m x # note` is placed); a line the parser rejects holds,
outside quotes, no `$`, backtick, glob, brace, `~`, parenthesis, redirection, `#` comment, backslash or second
line, and inside double quotes no `$`, backtick or backslash. And the folder of each commit,
the session folder after its `-C` options, is outside the folder of this repository (a repository nested in it
counts as this one) and inside another existing repository, as git itself resolves it, whose git directory,
objects and refs are not those of this repository (so a linked worktree of it is not another one). On Windows each
`-C` folder carries its drive (`C:/x`): a Git Bash `/c/x`, a `\x` or a `C:x` is not placed. Any other commit counts
as a commit of this repository.

### Protections

The only built-in protection applies whatever the workflow says, even without one: nobody edits the state
(`<git-dir>/polix/`), and no command line that names it may write files. It errs on the side of the guard. The text
of the line may write when it holds the name of a writer (`rm`, `mv`, `cp`, `tee`, `sed -i`...) or a `>` other than
`2>&1` and a redirection into `/dev/null`, even inside quotes (`> nul` counts: under Git Bash it may create a
file). On top of that, the line is parsed as bash, and it may write when a command of it, nested ones included,
redirects into a file other than `/dev/null`, has a word that writes the files it names (`rm`, `mv`, `cp`, `tee`, `sed -i`..., as the program or
as an argument, so `find -exec rm`, `xargs rm` and `sudo -u x rm` count), has a word naming one of the shells or
interpreters polix knows, whose script it does not see whole (such as `sh`, `bash`, `zsh`, `ksh`, `tcsh`, `pwsh`,
`powershell`, `eval`, `source`, `awk`, `perl`, `python`, `ruby`, `node` or `php`, with any version, as `python3.12`),
runs `.`, or runs a program whose name is not literal (`$SHELL -c ...`). For this protection names are compared
without case, since macOS and Windows run `Bash` as `bash`. Reading it is allowed, `cat
.git/polix/sessions/<id>.jsonl 2>/dev/null` included, and `polix log` prints it; a reading line that mentions a
writer, an interpreter or a `>` (`grep rm .git/polix/sessions/<id>.jsonl`) is refused too.
A command names the state by its absolute path or below a git directory (`.git/polix`,
`.git/worktrees/<name>/polix`), followed by a slash, a space, a quote, `;`, `&`, `|`, `)`, `*` or the end of the
line: the bare word `polix` is the binary, not the state. On macOS and Windows, whose file names ignore case,
the state is found in any case.

polix protects nothing else on its own: `AGENTS.md`, `CLAUDE.md`, `ai/rules/` and `polix.yaml` may be edited by
any agent unless the workflow protects them. With a valid `polix.yaml`, two protections of `guardrails` come right
after the protection of the state, before every other entry of `on`, for every actor, the main session included,
without exceptions; the first one that denies ends the evaluation of the event. `forbidden_commands` is applied by the
engine before the skip of the edits outside the repository; `protected_files` is also a shortcut that expands into
entries of `pre_edit`, placed before the others:

- `guardrails.protected_files` lists path globs that no actor writes, each a glob or a map of `path` (a glob or a list of globs) and `reason`
  (see [Guardrails](#guardrails)): it expands into one `block` entry of `pre_edit` per item, first among the entries
  of `pre_edit`, with the message `{path} is protected in polix.yaml: <reason>`, so it denies an edit of a matching
  path (never one outside the repository) and, on `pre_command` and `pre_commit`, a command that writes files and
  names one, which the check of the command line still reads from its globs.
  Reading is allowed. The reason names the path, `<path> is protected in polix.yaml: only a person changes it.`, or
  the protected glob a folder or a wildcard holds, `ai holds ai/rules/**, protected in polix.yaml: only a person
  changes it.` for `rm -rf ai`, and the log records a `deny` decision of the action `guardrails.protected_files`.
  When several items match a path, the first in file order gives the reason; the `reason` of an item replaces
  `only a person changes it.` after the path or the glob: `internal/platform/x.go is protected in polix.yaml: Ask
  your human.`
  A glob without `/` matches the name in any folder, so `polix.yaml` also keeps `examples/polix.yaml`; write
  `/polix.yaml` to protect only the file of the root. It covers the files git ignores, so `.env` is covered too,
  and it binds the skills as well: protecting `polix.yaml` or `ai/rules/` keeps the skills `workflow` and
  `rule` from writing them. For finer control, such as keeping only subagents away, use the condition
  `writes` with `actor` in a `pre_command` entry and `path` in a `pre_edit` entry. A protected file that a command
  changed anyway, past the check of its line, is put back after it runs, as any path a `block` of `pre_edit` covers (see
  [Files a command changed](#files-a-command-changed)).
- `guardrails.forbidden_commands` lists command patterns no actor runs: on `pre_command` and `pre_commit`, the
  first item in file order whose pattern matches any command of the line denies it, wherever it comes (`cd tmp &&
  rm -rf /`), with its `reason` or the default `This command is forbidden by polix.yaml: a person must run it.`,
  followed by the line; the log records a `deny` decision of the action `guardrails.forbidden_commands` at the
  line of the item. Each command is matched as written and in its normalized form, without assignments, the
  known wrappers and the global options of git (see the condition `command` in [Conditions](#conditions)), the
  ones nested in `bash -c '...'`, `sh -c`, `$(...)`, backticks, subshells, `if`, `for` and `eval` included: so
  `rm -rf*` denies `sudo rm -rf /`, `env X=1 rm -rf /` and `bash -c 'rm -rf /'`. Like `writes`, a check aimed at
  accidents: a pattern misses another spelling (`rm -fr /`, `git push -f`), a wrapper it does not know or one
  with an option that takes a value (`timeout 10 rm -rf /`, `sudo -u root rm -rf /`), a script that is not
  literal (`bash -c "$CMD"`) and a command run through another interpreter (`python -c '...'`).

Unlike the protection of the state, they need a valid `polix.yaml` (see [Failure policy](#failure-policy)).
`polix graph` draws both lists in a subgraph `guardrails` before the events.

The command line is parsed as bash by a real shell parser (the one of `shfmt`, `mvdan.cc/sh`), which gives each
command its exact words, quotes removed and `$'...'` decoded, and its redirections. A line it rejects, such as an
unclosed quote or a line of PowerShell, is read instead by a heuristic that splits it on `&&`, `||`, `|`, `;` and
`&` and respects quotes and backslashes. Each command of the line gives the program it runs (past variable
assignments, `sudo`, `env`, `xargs`..., and `git rm` and `git mv` as `rm` and `mv`), its arguments and its
redirections. It writes:

- the targets of its redirections inside the repository: `>`, `>>`, `>|`, `&>`, `>&file` and `x>AGENTS.md`
  without spaces. `2>&1`, an input, `/dev/null` and a path outside the repository write nothing, nor does `NUL`
  on Windows. A `>` inside quotes is text, not a redirection;
- every file it names, read or written, when the program writes by itself: `rm`, `mv`, `cp`, `tee`, `touch`,
  `ln`, `chmod`, `install`, `rsync`, `truncate`, `dd of=`, and `sed` or `perl` with `-i`. For these a folder that
  holds what a glob matches counts too: the literal folder a glob with a slash starts with, or a parent of it
  (`ai/rules` and `ai` for `ai/rules/**`, `docs` for `docs/secret.md`), and a word with wildcards that may reach
  it (`rm -rf ai/*`, and `rm *.md` for `AGENTS.md`, but not for `docs/secret.md`). `rm`, and `mv` for its sources,
  also count on the root and its parents (`rm -rf .`). The reason of `protected_files` names the protected glob a
  folder or a wildcard holds.

Reading is allowed: `cat CLAUDE.md > notes.txt`, `ls ai 2>/dev/null` or `rg install ai` write nothing protected.
On macOS and Windows the globs of `path` and `writes`, and those of `protected_files`, ignore case, so `.ENV` is
`.env` there. It is a
heuristic, aimed at accidents rather than at an agent determined to get around it, and it only stops a command
before it runs. It does not see the cases below; when the workflow watches the edits, the files those commands change
are still caught after they run, as edits that a `block` puts back (see
[Files a command changed](#files-a-command-changed)), except the files git ignores:

- a program that writes through an interpreter or another command: `python -c "open(...)"`, `find ai -delete` or
  `find ai -exec rm {} \;`, and a script of `bash -c`, `sh -c` or `eval` that is not literal (`bash -c "$CMD"`):
  the commands of a literal script, of `$(...)`, backticks, subshells and compound commands are checked as any
  other;
- a wrapper with an option that takes a value (`sudo -u root rm`, `nice -n 10 rm`, `xargs -I {} rm`), or one it
  does not know (`timeout 10 rm`): the wrappers it skips are `sudo`, `env`, `command`, `nohup`, `time`, `exec`,
  `xargs` and `nice`, with their options but not their values;
- a wildcard against a pattern that has wildcards too (`rm -f .env*` for `.env.*`, `rm ai/rules/*` for
  `ai/rules/*.yaml`): wildcards are only compared with literal paths and folders, and with a whole folder of `/**`;
- a path reached through `cd` (`cd ai && rm -rf rules`) or built by the command itself;
- quoting other than that of bash: on Windows a backslash before an ordinary character stays, for its paths (so
  there `rm AGENT\S.md` is not `AGENTS.md`, as it is on Linux and macOS), and a line the parser rejects is read by
  the heuristic, where `$'...'` is not decoded and, under PowerShell, a quoted path that ends in a backslash
  (`"ai\rules\"`) is read as an escaped quote.

### Files a command changed

The check of the command line guesses; polix also looks at what a command actually did. It does so only when the
workflow watches the edits: a valid `polix.yaml` with `guardrails.protected_files` or at least one entry on
`pre_edit` or `post_edit`, `format_on_edit` included. Otherwise nothing of this section happens and a command costs
nothing more.

1. On a `pre_command` that no protection denied and no entry blocked, after its entries (so a `run` of them that
   rewrites files is not taken for the command), polix computes the content hash (see [State](#state)) and writes
   an observed `snapshot` line with it, the HEAD commit, what git moves without HEAD (the commit of `refs/stash` and
   an operation stopped halfway, when there are) and a key. The key is the `tool_use_id` Claude Code gives the call
   of the tool, the same before and after it, so two commands running at once each pair with their own snapshot;
   Codex gives no id polix knows, so its key is the command line. On a line that commits, the snapshot waits for
   the `pre_commit` after it: polix writes it after the entries of `pre_commit`, and none when they block the commit.
2. On the `post_command`, after a command that succeeded or failed, since a failing command may have written files,
   polix reads the latest `snapshot` of the session, the actor and the key, writes an observed `watched` line with
   the same key, so that snapshot is compared only once, computes the hash again and lists the paths that differ
   between both trees (`git diff-tree`). The edits of the next steps are evaluated first; the entries of
   `post_command` run after them, and only when none of them refused the command, then, on a successful commit,
   those of `post_commit`, which has no watch.
3. Each changed path, a removed one included, becomes a `pre_edit` of that path, evaluated in the same hook call as if
   the agent had edited it with its edit tool, those the command removed last. A `block` of the entry that matches,
   `protected_files` among them, since it expands into one, puts that path back as the snapshot holds it, content
   and mode, or recreates it when the command removed it, or removes it when the snapshot did not hold it, without
   touching the index of the person. The command is refused once per blocked path with the message of the `block`,
   a space and `A command changed <path> and polix put it back.`, for example
   `a.go needs /polix:grill-me first. A command changed a.go and polix put it back.`, or, for a protected file,
   `.env is protected in polix.yaml: only a person changes it. A command changed .env and polix put it back.`
   It is logged as a `deny` decision of the entry, or of `guardrails.protected_files`: Claude Code shows it to the
   agent once the tool ran. When a file cannot be put back, its refusal ends with `A command changed <path> and
   polix could not put it back (<error>).`, and the user is warned with `polix could not put back <path> after a
   command changed it (<error>): put it back by hand`; the other blocked paths are still put back. The paths that
   no `block` covers stay as the command left them. A `block` with `once` observes and compares the hash of the
   content the command left, the same for every path of the command whatever the restores of the paths before it
   did, and the observations of the paths of its own call never make the same command count as reminded.
4. Each path that still exists also becomes a `post_edit`, after every `pre_edit`: `format_on_edit` formats it
   and an `inject` of `rules: "{path}"` brings its rules. A removed path never gets a `post_edit`, so no formatter
   runs on a missing file, and neither does a path that is a symbolic link, the entry itself decided by its type
   and not by where it points to (a link to a target that does not exist yet or a loop is one too, and so is a
   junction on Windows): a formatter would write through it to its target, which may lie outside the repository.
   A hard link is a regular file for git, so it is not told apart. As the edit already happened, a `run`, an `inject` and a `notify` on these edits reach
   the agent as context, logged as `inform`, and a failing `run` never refuses. When any `pre_edit` was refused, no
   `post_edit` and no entry of `post_command` runs, also for the paths that were not blocked: the agent redoes the
   command the proper way. The built-in protection of the state of polix is not applied again to these edits: it
   lives in the git directory, which no tree holds.

Some commands are left alone:

- When HEAD points to another commit than in the snapshot (a pull, a checkout, a reset, a rebase, a commit), or
  `refs/stash` does (a `git stash`), or an operation of git stopped halfway started or ended (a merge, a pull, a
  revert, a rebase or a `git am` stopped on its conflicts, a merge or a revert with `--no-commit`, a cherry-pick
  stopped on its conflicts, a merge or a pull with `--squash`, seen by `MERGE_HEAD`, `CHERRY_PICK_HEAD`,
  `REVERT_HEAD`, `SQUASH_MSG`, `rebase-merge` or `rebase-apply` in the git directory), the changes are git's:
  nothing is put back nor evaluated, so a merge, a checkout or a stash is never undone, and the log records a `skip`
  decision of the action `builtin` that names both values.
- When a command changed more than 25 paths, as a dependency install or a code generator may, every path still
  becomes a `pre_edit`, but only its `block` entries are evaluated and no `post_edit` follows: the agent gets one
  context with the count, logged as an `inform` decision of `builtin`, besides the reasons of any block.
- Without a `snapshot` (an unknown hash before the command, a workflow that started watching while it ran, a
  `pre_command` that did not reach polix), when the latest one of the key was already compared (a `watched` line
  comes after it) or with a log that cannot be read, the `post_command` answers as without this section. Two trees
  that cannot be compared (one pruned by `git gc`, git failing) evaluate nothing and warn the user.

The cost is two content hashes per command, about 25 ms each on this repository, and the comparison of the trees.
The check of the command line still runs before every command, so `rm AGENTS.md` is denied before it runs, not
repaired after.

### Failure policy

- Outside a git repository, or without `polix.yaml`, only the built-in protection applies.
- An invalid workflow blocks edits and commands (fail closed) with the problems found, so a broken file is
  noticed at once, except what fixing it needs: the main session may edit `polix.yaml`, any actor may run
  `polix config check`, `polix config fmt --check`, `polix update`, `polix doctor` and `polix version` (optionally
  after a `cd`, never with a redirection but `2>&1` or `1>&2`, and every command of the line parsed as bash, the
  ones nested in a substitution included, must be one of them, so `polix doctor $(rm -rf ai)` is refused while
  `polix doctor "x>y"` passes, and a line with `if`, `for`, `case`, a function or `[[ ]]` is refused; a line the
  parser rejects is refused when it holds `$(`, a backtick, `<` or `>`),
  and edits outside the repository or
  of ignored files go through as always. The built-in protection still applies, but
  `protected_files` and `forbidden_commands` do not: an ignored `.env` of `protected_files` may be edited until the
  file is fixed. It never blocks a stop, which
  would trap the agent in a loop. When a problem names something unknown, the reason adds that it may be an
  option of a newer polix, to update instead of removing it; a name of the old vocabulary is reported with its
  new spelling instead (see [Names of the old vocabulary](#names-of-the-old-vocabulary)), and a name of `on` that
  git can never give its hooks, in `check_on_save` (`{path}`, `{command}`, `{commit}`, `{subject}` or
  `wait_agents`), gets no such hint either; an entry written in `githooks` keeps it.
- A diff that cannot be measured makes `changed_lines`, `changed_files` and `risk_score` hold (fail closed), with
  one warning per call that names the cause.
- A workflow that `requires` a newer polix than the one running is not broken but ahead: it blocks the same way,
  asking to run `polix update`, and not even the main session may edit `polix.yaml`, so the agent does not take
  options out of it to please an old binary. A development build ignores `requires`, and `polix config check`
  rejects one that is not a version like `0.2.0`.

## polix.yaml

`examples/polix.yaml` is a complete team workflow (ticket, plan, builder, tests, reviewer, commit), annotated as a
reference of every option;
a test validates it. [reference.md](reference.md) describes every key, event, condition and verb one by one.

```yaml
version: 1
path: ai              # the folder of the AI: rules/, plans/, reports/ and tasks/ (optional, default ai)
requires: 0.3.0       # oldest polix the file needs (optional); the lifecycle shortcuts need a newer one
base_branch: [main, dev]  # branch, or candidates, a change merges into, for rules check --run --changed (default main)
stop_retries: 3       # loop guard of every block on stop and subagent_stop, per entry (default 1)
requirements: [go, golangci-lint]  # programs the repository needs on the PATH: told to the AI, never blocking
guardrails:           # the basics every project wants (optional)
  builtin:                                        # the built-in good practices, each true when left out
    forbid_commit_no_verify: true                 # no git commit that skips the hooks of git
    forbid_git_destructive_commands: true         # no forced git push, git reset --hard nor forced git clean
    format_polix_files: true                      # polix config fmt and polix rules fmt after an edit of them
    check_polix_files: true                       # polix config check on a commit that stages polix.yaml (githooks)
  protected_files: [".env"]                       # path globs no agent writes, the main session included
  protected_branches: [main]                      # branches nobody commits on
  forbidden_commands:                             # commands no agent runs, each command of the line as written
    - pattern: "git push*--force*"
      reason: "No force pushes"
  forbidden_skills:                               # skills no one starts, typed or called; a block first on skill
    - pattern: "engineering:*"
      reason: "Use polix:review."
  exec_on_start:                                  # runs on every session start; a failure informs
    - run: "uv sync --locked"
  format_on_edit:                                 # runs on each edited file of its path; a failure informs
    - run: "gofmt -w {path}"
      path: "*.go"
  format_on_save:                                 # runs right before the agent stages files; a failure blocks
    - run: "npx eslint --fix"
      changed: "*.ts"
  check_on_stop:                                  # must pass before the agent ends its turn
    - run: "go test ./..."   # waits for running subagents unless wait_agents: false
      changed: "*.go"
      also_on_save: true     # also on every commit, as an item of check_on_save (optional, default false)
  check_on_save:                                  # must pass on every commit, whoever makes it (githooks)
    - run: "golangci-lint run ./..."
      changed: "*.go"
rules:
  run:                # how a check of a rule runs, by the glob of its file (optional)
    "*_test.go": [go, test, "{dir}", -run, "^Test({names})$"]
risk:
  weights:            # factor of each path glob in risk_score, first match wins (optional, default 1)
    "*_test.go": 0.5
    "internal/core/**": 3
vars:
  key:   # first group of the branch name, used as {key}
    branch: "^([A-Z][A-Z0-9]+-[0-9]+)"
on:
  <event>:
    - when: { <condition>: <value>, ... }    # optional: all must hold
      unless: { <condition>: <value>, ... }  # optional: skip the entry when all hold
      action:                                # required: exactly one verb, block, run, inject, notify or warn
        block: <message>                     # or a map of message and once: true
    - action:
        run: <command>                       # or [<arg>, ...], or a map of command or rules, message, always
    - action:
        inject: <text>                       # or a map of file, text or rules, and always
    - action:
        notify: <message>                    # or a map of message and always
    - action:
        warn: <message>                      # a message only
githooks:             # the gates git runs on every commit, whoever makes it (optional; see below)
  <pre_commit|commit_msg>:
    - when: { <branch|changed|message>: <value>, ... }
      unless: { <branch|changed|message>: <value>, ... }
      action:
        block: <message>                     # or run: <command>, or a map of command and message
```

An entry has two parts: when it applies (`when` and `unless`) and what it does (`action`). A comment of YAML is
the place for its reason, for people; the message of a `block` or a `run` is the reason the AI reads, and the
message of a `notify` is what the user reads.

### Requirements

`requirements` lists the programs the repository needs on the PATH, by name: the linter, the test runner, the
formatter its workflow runs. A program missing on the machine of the session would otherwise show up late, as a
check that fails at the end of the turn; polix tells it at the start instead, and never blocks because of it.

```yaml
requirements: [go, golangci-lint]
```

- polix checks only the programs listed, plus `git`, which polix itself runs: it adds it at the end of a list that
  does not name it, so the OK line of `polix doctor` counts it. It never reports git as missing there, since both
  look the programs up only once git runs: without git the hook tells nothing and `polix doctor` fails in the area
  `git`. It never derives the programs from the commands of the workflow, and it never checks their versions.
- On the first `prompt` of a session, before the entries, the hook looks each program up and, when some are not
  on the PATH, tells the AI, as a context, `These programs that polix.yaml requires are not on the PATH: <names>.
  Before doing anything else, tell the user which ones are missing and propose the commands that would install
  them; install nothing without the user's approval.` It is a once-only
  context of the session, as a once-only `inject`: the later prompts of the session do not repeat it, it is due
  again after a `start` of the session (a new session, a resume, a clear or a compaction) and when the set of
  missing programs changes, and a prompt that an entry refuses does not count it as told. `start` never tells
  it, and the hook looks nothing up without `requirements`.
- `polix doctor` gives one warning of the area `requirements` per missing program,
  `<program> is not on the PATH: polix.yaml requires it`, or one OK line, `<n> programs of requirements on the
  PATH`, when the PATH runs them all. A missing program never makes it fail, and `polix doctor --hook`, run at the
  session start, lists the missing ones too.

A program is looked up as polix itself finds the command of a `run`: on the PATH the hooks give polix, which may
differ from that of an interactive shell. On Windows the lookup tries the extensions of `PATHEXT`, so write the
names without extension: `golangci-lint` finds `golangci-lint.exe` there, while `golangci-lint.exe` would be
missing on macOS and Linux. A shell alias or function, a script without extension that only Git Bash runs, and a
program found only in the current folder count as missing.

`polix config check` reports a single name, a key of the map that is not a list or an item that is not a name, at its line, with the form the
key takes (`requirements takes a list of programs, as [go,
golangci-lint], or a map with programs and variables, as {programs: [go], variables: [GITHUB_TOKEN]}`), an empty name as
`requirements: a program name cannot be empty`, and a name with spaces around it, a path (`bin/tool`, which the
lookup would resolve against the working folder instead of the PATH) or a repeated name, each with its own message.
`polix config fmt` places the key right before `guardrails`,
keeping the order of its programs. A polix older than the key rejects it as an unknown key, so a file that uses it
sets `requires` to a release that knows it. `polix graph` does not draw it, since it enforces nothing.

#### Environment variables

`requirements` also takes a map, whose `programs` is the list above and whose `variables` lists the environment
variables the sessions need set, such as a token. Both keys are optional, and the list is the short form of
`programs`. A polix older than 0.20.0 rejects the map form, so a file that uses it sets `requires: 0.20.0`.

```yaml
requirements:
  programs: [go, golangci-lint]
  variables: [GITHUB_TOKEN]
```

- A variable is missing when it is undefined or empty. polix never reads its value beyond that, nor logs nor shows
  it. With only `variables`, no program is looked up, not even `git`.
- On the first `prompt`, the missing variables join the once-only context of the programs, after them, in one
  context keyed by every missing name: `These environment variables that polix.yaml requires are not set: <names>.`,
  which then ends with `Before doing anything else, tell the user which ones are missing and propose how to install
  or set them; install or set nothing without the user's approval.` With only programs missing, the context is the
  one above.
- `polix doctor` warns, in the area `requirements` and after the lines of the programs, once per variable not set
  in file order, `<VAR> is not set: polix.yaml requires it`, or gives one OK line, `<n> environment variables of
  requirements are set`. It never fails because of them.
- A variable is looked up in the environment polix runs with, the one the hooks give it, with the case rules of the
  system: Windows finds a variable whatever the case of its name, while Linux and macOS do not.
- `polix config check` reports an empty name (`requirements: an environment variable name cannot be empty`), a name
  that is not a POSIX name, such as `$GITHUB_TOKEN` (`requirements: "<name>" is not a valid environment variable
  name`), and a name repeated within its list; a name in both lists is no repetition. A key other than `programs` and
  `variables` is `requirements: unknown key "<key>": use programs or variables`. `polix config fmt` writes
  `programs` before `variables` and keeps the form written.

### Guardrails

`guardrails` holds the built-in good practices, `builtin`, and the basics as eight shortcuts, each with exactly one
form but one: `protected_branches` takes a list of strings, `protected_files` a list whose items are each a string
or a map, and the others a list of maps. They come in
three groups, which `polix config fmt` writes in this order:

- `builtin`, what polix applies by itself unless the repository turns it off (see
  [Built-in good practices](#built-in-good-practices)).
- The protections, what no actor may do: `protected_files`, `protected_branches`, `forbidden_commands` and
  `forbidden_skills`.
- The lifecycle shortcuts, each a command run at one moment of the work, in the order the work reaches them:
  `exec_on_start`, `format_on_edit`, `format_on_save`, `check_on_stop` and `check_on_save`. The verb says what the
  command does, `exec_` prepares, `format_` changes files and `check_` gates; the suffix says when.

`run_on_stop`, the old name of `check_on_stop`, is an unknown key of `guardrails` reported with the hint
`use check_on_stop`, never with the hint of a newer polix.

`protected_files` and `forbidden_commands` are protections of the engine, which the workflow holds as lists
(`workflow.Workflow.ProtectedFiles` and `ForbiddenCommands`) and the hook applies before every entry, also on the
files git ignores, to every actor and without exceptions (see [Protections](#protections)); `protected_files` also
expands into the first entries of `pre_edit`, so its edits are denied as any `block` of `pre_edit`:

- `protected_files`, a list of path globs, each written as a string (`- AGENTS.md`) or as a map of `path` and an
  optional `reason` (`- { path: "internal/platform/**", reason: "Ask your human." }`): no actor edits a matching
  path nor runs a command that writes one. The reason of the denial names the path and then the `reason` of the
  first matching item, or `only a person changes it.`; an empty `reason` is none. A map needs a `path`
  (`guardrails.protected_files: an item needs a path`), takes no other key and only text values.
  A polix older than it rejects a map item, so a file that uses one sets `requires` to a release that knows it.
- `forbidden_commands`, a list of items with `pattern` and `reason`: no actor runs a line in which a command matches a
  pattern; the reason is the `reason` of the first matching item, or `This command is forbidden by polix.yaml: a person
  must run it.`, followed by the line.

The other seven are only sugar: the loading of polix.yaml (`internal/app/workflow/adapters`, through
`workflow.Guardrails.Expand` and `workflow.Guardrails.Githooks`) expands each one into entries of `on`, or of
`githooks` for `check_on_save`, so the hook, `polix graph`, the repeat rules and the loop guard see them as any
entry.

`forbidden_skills`, a list of items with `pattern`, a skill glob as the condition `skill` takes it, and an optional
`reason`, expands each item without problems into a `block` first on `skill`, before the entries written there, with
`when: { skill: <pattern> }`, its `reason` or `The skill {skill} is forbidden by polix.yaml.`, the line of its item
and the origin `guardrails.forbidden_skills`. It refuses typed skills too, with their prompt; a typed skill comes as typed, so `/code-review` comes as
`code-review` even for the skill of a plugin, and `engineering:*` does not refuse it: forbid that name too, or
`*code-review` for both. `polix config check`
reports at its line an item without pattern (`guardrails.forbidden_skills: an item needs a pattern`), a pattern or
reason that is not a text, and a pattern that starts with `/` (`guardrails.forbidden_skills: a pattern names a skill
without its leading /`). polix only sees skills that start, so Codex, without the event `skill`, never blocks one. A
polix older than it reports the key as unknown: a file that writes it sets `requires` to the release that ships it.

- `protected_branches: [<name>, ...]`: a regular entry on `pre_commit` with `branch`, the anchored regular
  expression of the names (`*` matches any text), and the message
  `{branch} is protected in polix.yaml: create a branch for this change and commit there.`
- `exec_on_start`, a list of items with `run` and `message`: a regular entry on `start` per item, without `when`,
  that runs its command with `always`, so it runs on every start of a session (startup, resume, clear and
  compaction), also on a content it passed on. Its entries come after the entry that installs the hooks of git and
  before the entries of `start` written in `on`; a failure never blocks the start: its message and output reach the
  AI as context.
- `format_on_edit`, a list of items with `run`, `path` and `message`: a regular entry on `post_edit` per item that runs
  its command, with the condition `path` when it has one (the edited file, not `changed`).
- `format_on_save`, a list of items with `run`, `changed` and `message`: a regular entry on `pre_command` per item
  that runs its command, with the condition `command: ["git add*", "git stage*"]` and `changed` when it has one. So it
  runs right before a command line of the agent that stages files, also one with a `git commit` after the `git add`,
  when a file not committed yet matches; a failure blocks the line, and a run that passed is not run again on the same
  content. `git commit -a`, `-am`, `--all` and paths after `git commit` stage without `git add`: no item runs on them.
- `check_on_stop`, a list of items with `run`, `changed`, `message`, `wait_agents` and `also_on_save`: a regular entry
  on `stop` per item
  that runs its command, with the condition `changed` when it has one. An item waits for the subagents still running by
  default: its entry also has `agents_are_running: false`, so while a subagent of the session runs, in the background or
  interrupted without its end reaching polix, its check is skipped, and it runs on the next `stop` after the subagents
  end. When at least one item waits, one more entry goes last on `stop`, after the entries written in `on`: a `notify`
  with `always`, under `agents_are_running: true` and a `changed` with the globs of every item that waits (none when one
  of them has none), so every stop that holds a check back tells the user once `check_on_stop waits for the subagents
  still running: its checks run on the next stop after they end.` `wait_agents: false` keeps an item running whether
  subagents run or not, as before; any other value than `true` or `false` is a problem at the line of the item.
  `also_on_save: true` writes a check once for both moments: the item also runs on every commit, as an item of
  `check_on_save` with its `run`, `changed` and `message`, in one more entry of `githooks.pre_commit` after those of
  `check_on_save` and before those written there, from `guardrails.check_on_stop` at the line of the item;
  `wait_agents` applies only to its entry on `stop`. Its strings are then also checked with the vocabulary of
  `githooks`, so a placeholder git can never give (`{path}`) is the problem `guardrails.check_on_stop: unknown
  placeholder {path} (githooks allow {branch}, {root}, or a variable of vars)`, never with the hint of a newer polix. It is
  `false` when left out, and another value is the problem `guardrails.check_on_stop: also_on_save must be true or
  false`. A polix older than it reports `also_on_save` as an unknown key of the item, so set `requires`.
- `check_on_save`, a list of items with `run`, `changed` and `message`: a regular entry on `githooks.pre_commit` per
  item, before the entries written there, that runs its command, with the condition `changed` of `githooks` (the files
  staged for the commit) when it has one. git runs it on every commit, whoever makes it, a person too (see
  [The gates of git: githooks](#the-gates-of-git-githooks)): a failure aborts the commit with the message and the line
  `<command> failed: <error>`, and the first failure ends the evaluation. Its strings take only the placeholders of
  `githooks.pre_commit` (`{branch}` and the variables of `vars`), it has no `wait_agents` since git does not know the
  subagents, and its problems start with `guardrails.check_on_save` at the line of the item
  (`workflow.Entry.From`); a placeholder git can never give its hooks (`{path}` and `{command}`, of an event of an
  agent, `{commit}` and `{subject}`, of a commit already made) or `wait_agents` there never suggests a newer polix
  (`workflow.Problem.Known`), while a measure git can compute (`{changed_lines}`, `{changed_files}`,
  `{risk_score}`) may. An item makes every session start install the hooks of git, as an entry of `githooks`
  does.

In each event the entries of `forbidden_skills`, `builtin`, `protected_branches`, `exec_on_start`, `format_on_edit`, `format_on_save`
and `check_on_stop` come first, then the entries written in `on`, each group in the order of the file, the notify of
`check_on_stop` aside; on `githooks.pre_commit`, those of `check_polix_files`, `check_on_save` and the items of
`check_on_stop` with `also_on_save` come before the entries written there. Each expanded entry takes the line of its
item, or of `builtin`, so the messages of `polix config check`, the keys of the repeat rules and the loop guard tell
them apart, and the path of its shortcut (`workflow.Entry.From`), which `polix graph` names; `polix graph` draws the
items of `forbidden_commands` the presets of `builtin` add, each `from guardrails.builtin.<key>`, then
the written `forbidden_commands` in a subgraph `guardrails` before the events, and the items of `protected_files` as
the entries of `pre_edit` they expand into, each `from guardrails.protected_files`, and the entries
of `githooks` in a subgraph `githooks.<event>` after them. `polix config check` reports a value in another form than
its own (a single string where a list goes, a string where a map goes) with the expected form, an unknown key inside
`guardrails` or inside an item, an empty glob, pattern or branch, an item without `path`, `pattern` or `run`, and
the problems of the entries they expand into, each at the line of its item. A polix older than the shortcuts rejects
`guardrails` as an unknown key, so a file that uses them sets `requires`. [reference.md](reference.md#guardrails)
describes each one with its expansion.

#### Built-in good practices

`guardrails.builtin` is a map of four switches, each `true` when left out, as is the whole map, so every repository
with a `polix.yaml` gets them without writing them, and turns each one off on its own with `false`:

```yaml
guardrails:
  builtin:
    forbid_commit_no_verify: true          # refuses git commit --no-verify and -n
    forbid_git_destructive_commands: true  # refuses git push --force, git reset --hard and git clean -f
    format_polix_files: true               # polix config fmt and polix rules fmt after an edit of them
    check_polix_files: true                # polix config check on a commit that stages polix.yaml
```

- `forbid_commit_no_verify` refuses a `git commit` that skips the hooks of git, in every repository, with gates of
  git or without them, through three items of `forbidden_commands`: `git commit*--no-verify*`, `git commit* -n *`
  and `git commit* -n`, so `-n` counts as a word of its own, followed by a space or at the end of the command. The
  refusal is `Never skip the git hooks: fix what they block and commit again.` followed by the line.
- `forbid_git_destructive_commands` refuses a forced `git push`, `git reset --hard` and a forced `git clean` through
  five items of `forbidden_commands`: `git push*--force*` (which also covers `--force-with-lease`), `git push* -f*`,
  `git reset*--hard*`, `git clean* -f*` and `git clean*--force*`, each with its reason followed by the line:
  `Never force a push: ask the user to run it if it is needed.`, `git reset --hard discards changes for good: ask the
  user to run it.` and `git clean -f deletes untracked files for good: ask the user to run it.`
- `format_polix_files` expands into two entries first on `post_edit`, before those of `format_on_edit`: `polix
  config fmt` when the edited path is the `polix.yaml` of the root (`/polix.yaml`), and `polix rules fmt` when it
  is a yaml file of the rules folder (`<path>/rules/*.yaml`, `ai/rules/*.yaml` by default). Neither has a message,
  so a failure reaches the agent as the output of the command. A written `format_on_edit` item that runs the same
  command is kept and runs too: the second run is skipped, since it already passed on the same content.
- `check_polix_files` expands into the first entry of `githooks.pre_commit`, before those of `check_on_save`:
  `polix config check` when a staged file is the `polix.yaml` of the root. The rules are not checked there: run
  `polix rules check` in CI or by hand, since a commit that stages a rule does not validate it. Being an entry of `githooks`, it makes every session start install the hooks of git
  (`polix install --githooks`), which needs git 2.54 or later and informs the agent when it fails: a repository on
  an older git sets `check_polix_files: false` to stop that warning.

The two blocks are presets of `forbidden_commands`: at load they expand into the items above, placed before the
items written in `forbidden_commands`, each at the line of `builtin` (0 when the file leaves it out). So they are
protections as any item of `forbidden_commands`: they apply to every actor, the main session included, only with a
valid `polix.yaml` present, and each pattern is matched against the text of each command of the line, as written and
normalized (without assignments, wrappers such as `sudo` and the global options of git, so `git -C . commit
--no-verify` counts), nested ones the shell parser reads included (`bash -c "git commit -n -m x"`). The option counts
in any position after the subcommand, since each pattern has a `*` before it. Being matched against the text, a
commit message that cites `--no-verify` or a word `-n` is refused too (`git commit -m "skip --no-verify"`), while a
mention in another command passes (`echo "git push --force"`). The log records the denial from
`guardrails.builtin.<key>` and `polix graph` draws each item with its pattern, its reason and that origin; the
entries of the other two carry that origin in the log and in `polix graph`.

`polix config check` reports a value other than `true` or `false` as `guardrails.builtin: <key> must be true or
false`, keeping the practice on, an unknown key as `unknown key "<key>" in guardrails.builtin (forbid_commit_no_verify,
forbid_git_destructive_commands, format_polix_files, check_polix_files)`, each at the line of its key, and a value that
is not a map as `guardrails.builtin takes a map of true or false, as { forbid_git_destructive_commands: false }`.
`polix config fmt` writes `builtin` first in `guardrails`, with its keys in the order above. A polix older than
`builtin` reports it as an unknown key of `guardrails`, so a file that writes it sets `requires`.

`path` places the folder of the AI, relative to the root, `ai` by default; it holds four folders: `rules/`, the rules
polix reads, injects and checks, `plans/`, the plans the skill `spec` writes, `reports/`, the reports of audits and
reviews, and `tasks/`, the backlog the skill `task` writes. It is cleaned (slashes, no spaces around it, no `./` nor
trailing slash). `polix config check` reports an absolute path, the root itself, a path out of the root (`..`) or a
glob, as `path "../x" must be below the root`. polix reads only `<path>/rules`, its `*.yaml` and
not its subfolders, and moves or creates no folder; the four reach the agent in the start context on every `start`,
so the skills write where the repository says and pass the folder of rules to the agents of the plugin.
The keys `rules.path`, `plans`, `reports` and `guidance` are removed: `polix config check` reports each one with a
hint that tells how to migrate it (`rules.path` becomes the top-level `path`, the folder that holds `rules/`; `plans`,
`reports` and `guidance` are removed), and never suggests a newer polix for them.

`rules.run` maps a glob, matched against the `check` of a rule as the globs of `scope` are (without `/` against its
base name, with `/` against its path relative to the root, `**` crossing folders), to the argv that runs it from the
root, without a shell; the first glob that matches wins, in the order of the file. So `tests/architecture/*_test.go`
and `tests/e2e/*_test.go` may have different runners. The argv may use the singular placeholders `{file}` (the
check, relative to the root, with `/`), `{dir}` (its folder as `./<folder>`, `./` at the root), `{id}` (the id of
the rule, `GOARCH-4`) and `{name}` (the id with only its letters and digits, `GOARCH4`), and the plural ones
`{names}` (the names of a group joined with `|`, a regex alternation), `{files}` and `{dirs}` (one argument per
distinct file or folder of the group, in the order of the rules; each must be a whole argument).

The checks of one runner whose argv, with the singular placeholders expanded, is the same share one invocation,
where the plural placeholders cover them all: `[go, test, "{dir}", -run, "^Test({names})$"]` runs once per folder,
`[go, test, ./...]` once for all its rules, and a runner with `{name}` once per rule. A shared invocation that
passes makes every rule of it pass. One that fails runs each of its rules again alone, with the plural placeholders
reduced to that rule, and those runs decide them; when the argv of a rule alone is the shared one (no placeholder
tells the rules apart), every rule of the group fails with the shared output. The runs are sequential, and the
timeout of a check (5 minutes) applies to each invocation. A check that no
glob matches runs as a program, as before: through its shebang, or on Windows through its interpreter by extension
(see `run` with `rules` below). On Windows a runner whose program is `bash`, `sh`, `python`, `python3` or `py` runs
the program of that name the PATH finds (an active virtualenv wins), unless it is an alias of the Store or, for
`bash` and `sh`, the bash of WSL in the Windows folder; then the interpreter that lookup finds (the bash of Git for
Windows, the py launcher, python3 or python), with the arguments of the runner kept. There are no default runners.
`polix config check` reports a runner with an empty argv, an empty glob, `{files}` or `{dirs}` inside a longer
argument, or an unknown placeholder. So a rule may be decided by any file, a Go test among them: with the runner above, the
rules of `tests/architecture/` run together as `go test ./tests/architecture -run ^Test(GOARCH1|GOARCH2|...)$`, and
when it fails, `GOARCH-4` (`check: tests/architecture/goarch04_test.go`) runs alone as
`go test ./tests/architecture -run ^Test(GOARCH4)$`.

The start context is the text polix injects into the agent by itself on every `start`, with no switch to turn it
off. Its rules on git allow every form polix recognises and name only what it misses, so the gates of staging and
committing apply: stage files with `git add <paths>` or `git stage`, never `git commit -a`, `-am`, `--all` nor
paths after `git commit`, which stage without a `git add` the entries of `git add*` could see; run `git commit` by
its name, never through a git alias, a variable, a script or a wrapper such as `timeout`, which polix does not
recognise as a commit; end the line with the `git commit`, or follow it only with `&&`, since after `;` or `|` polix
cannot tell whether it succeeded and gives no `post_commit`; and pass the message with `-m`, `-F` or a heredoc inside
`-m`, so git never opens an editor. A commit chained with `&&` or wrapped in `bash -c` is recognised, and the rules
allow it. `TestStartRulesForms` of `internal/app/hook/features/answer` pins every form against the recognition of commands.
Then it names the root of the working tree, with forward slashes on every
system, and the four folders below `path` (`rules/`, `plans/`, `reports/` and `tasks/`), each with its purpose, so
the agent and the skills use them instead of assuming `ai/`. The text is the template
`templates/session_start.md.tmpl`, embedded in the binary (`text/template`, with the root and `path`), rendered as
one context. It is injected only with a valid `polix.yaml`, to Claude Code and Codex, on every source of the event
(startup, resume, clear and compaction), before the contexts of the `start` entries, and in English; `subagent_start`
gets none of it. It asks the agent to cooperate and blocks nothing. It no longer asks to change files only with the
edit tool: a repository that wants it writes an `inject` on `start`.

Events: `start`, `prompt`, `skill`, `subagent_start`, `pre_edit`, `post_edit`, `pre_command`, `post_command`,
`pre_commit`, `post_commit`, `subagent_stop` and `stop`.
`skill` is a skill that starts, whether the user typed it (`/spec`) or the agent invoked it through the tool `Skill`
(`PreToolUse` of Claude Code; `install` adds `Skill` to the matcher of that hook). A typed skill comes right after
the `prompt` of the same call, so the entries of `prompt` act first. It is detected by the shape of the prompt, never by
looking skills up on disk: a slash first, then a name that is not empty and holds no slash, then whitespace or the
end, so `/tmp is full` fires `skill` as the skill `tmp` and `/tmp/foo` fires nothing. It allows `run`, `inject`,
`block` and `notify`; a `block` refuses the skill, and a typed one with its prompt. It gets neither the start context nor the context
of `requirements`. Every `inject` of it acts every time the skill starts, as on `start` and `post_commit`, whatever
`always` says, so a skill run many times repeats its context. Its condition is `skill` and its placeholder `{skill}`.
Two limits: a forked skill (`context: fork`) fires the event like any other, but its `inject` reaches the caller, not
the skill, so the context of a forked skill belongs on `subagent_start`; and the detection by shape takes any typed
slash word for a skill. Codex is not implemented. A polix older than the event reports `skill` as unknown, and
an older one rejects the condition and the placeholder too, so a file that uses them sets `requires` to a release that
knows them (the first after 0.12.1). `polix doctor` warns when the `PreToolUse` hook of the repository does not watch
the tool `Skill`, so the agent's calls of it fire nothing until `polix install --hooks` is run again.
`post_commit` is a commit of the agent that succeeded: it comes after the `post_command` of a command line that holds
a `git commit`, so a team can remind the agent of the docs or of the Jira ticket right after each commit. It cannot
be stopped, since the commit already happened, so `block` and the condition `exit` are rejected there. Every `inject`
and `notify` of it acts every time, whatever the log holds. `changed`, the measures and their placeholders look at the
commit just made, and `{commit}` and `{subject}` give its short hash and subject. A polix older than the event reports
`post_commit` as unknown, so a file that uses it sets `requires` to a release that knows it. It does not cover the
commits a person makes without the agent: those belong to [githooks](#the-gates-of-git-githooks).
`stop` is the main session about to end its turn, and `subagent_stop` a subagent about to end: they are
separate events, so the entries of `stop` never run when a subagent ends.
`subagent_start` is a subagent that starts, with a new context, before its first tool use; `actor` is its type.
Its injects and the failures of its runs reach the subagent as context, so a subagent that only reads, such as a
reviewer, gets the rules even if it never edits nor runs a command. It cannot be stopped, and it gets neither the
start context nor the context of `requirements`, which are told to the main session.
This is how a project gives the agents of the plugin its method of work: `polix:builder` builds a task in the way
that best fits its work and imposes no method by itself, neither test first nor a baseline, so a repository that
wants them injects them, as this one does with `inject: { file: ai/ctx/builder.md }` on `subagent_start` with the
actor `polix:builder`; the tests its plans ask for reach `spec` the same way, with an `inject` on `skill` for
`polix:spec`. A build without subagents, which follows `builder.md` in the session, fires no `subagent_start`, so
the method of the builder does not reach it.

Conditions:

- `branch`: the current branch matches a regular expression.
- `skill`: one of the names given (a text or a list) matches the full name of the skill that starts, as it came
  with the prefix of its plugin (`polix:spec`). Each name is a skill glob compared with the whole full name: `*`
  matches any text, colons included, and the rest matches itself, with case. A name without a colon also matches
  inside any plugin, so `spec` matches `spec` and `polix:spec`; a leading colon matches only the bare skill, so
  `:spec` matches only `spec`; any other colon pins the plugin, so `polix:spec` matches only `polix:spec`, and does not
  match a typed `/spec`, which comes as `spec`. A blank name never holds. Only on `skill`.
- `var`: a variable of `vars` has a value.
- `path`: the edited path matches a glob (or a list), also of a file git ignores; only on `pre_edit` and
  `post_edit`. On macOS and Windows,
  whose file names ignore case, it ignores case too, as `writes` and the protection of the state do.
- `changed`: a file not committed yet (changed since HEAD, or untracked and not ignored) matches a glob (or a
  list). The flow is reviewed commit by commit: once committed, a change no longer counts, whatever `base_branch` says,
  so gates that must hold before a commit belong on `pre_commit`.
- `file`: a file of the working tree matches a glob, git-ignored files and those under `.git` included; with
  `contains`, it also holds that text. A glob with a folder only looks inside it, and one without looks at the whole
  tree, so give it a folder. `contains` is only
  valid next to `file`, and never inside `any`, where it would hold on its own and make the `any` always true.
- `command` and `exit`: a command of the line matches a pattern (`*` matches anything, line breaks
  included) and its exit code.
  `command` only on `pre_command`, `post_command`, `pre_commit` and `post_commit`; `exit` only on `post_command`.
  The line is split into its commands (`cd x && just test 2>&1 | tail -3` runs `cd x`, `just test 2>&1` and
  `tail -3`, quotes respected), and each one is matched on its own. The commands nested in it count too: those of
  a subshell, a block, `if`, `while`, `for`, `case` and a function, of `$(...)`, backticks and `<(...)`, of the
  literal script of `sh -c`, `bash -c` or `zsh -c` (wrappers such as `sudo` included), of a here-document, read as
  written with its expansions, or a literal here-string given to one of them reading stdin, directly or through a
  pipe (`bash <<EOF`, `bash - <<'EOF'`, `cat <<'EOF' | bash`), and of `eval` with literal words. A pattern
  holds on a command
  as written or in its normalized form: without its leading assignments, without the wrappers `sudo`, `env`,
  `command`, `nohup`, `time`, `exec`, `xargs` and `nice` with their options, and without the global options of git
  before its subcommand (`-C <dir>`, `-c <k=v>`, `--git-dir`, `--work-tree`, `--no-pager`...). So
  `command: "git add*"` holds for `git add .`, `git -C x add .` and `sudo env FOO=1 git add .`, and not for
  `git commit -m "add foo"` nor `echo "git add"`, whose `add` is an argument.
  The exit code of the line only counts for a command whose failure propagates to it, alone, last or followed by
  `&&`: in `just test | tail`, `tail` decides it, so `exit: 1` does not hold. A command of a subshell or a block
  propagates as the subshell does, and the last command of a `bash -c` script as the `bash -c`; a command inside
  `$(...)`, `eval`, a condition, a loop or a branch never does, nor one negated with `!` (`! just test`). A
  command of the AI may trigger an
  `inject` this way, but it never counts as a check that passed (see
  [What polix observes](#what-polix-observes-and-finished)).
- `writes`: a command of the line writes files and names a path that matches a glob (or a list), with the same
  heuristic as `protected_files` (see [Protections](#protections)); reading does not count. Only on `pre_command`, `post_command` and `pre_commit`.
- `actor`: who acts, `session` or the subagent type. An agent of a plugin is named with its prefix, as
  `polix:reviewer`; an agent of `.claude/agents/` by its bare name.
- `started`: a skill name, or a list of them (any holds), matched as `skill` matches it (a skill glob of the full
  name), started earlier in this session. It holds on every event, whatever the branch,
  HEAD or content, so a commit never resets it; the start of the current event does not count for itself. A start
  blocked by polix never counts, but a `Skill` call polix let through and Claude Code or the user refused afterwards
  does, since polix answers before that refusal. `polix config check` rejects an empty list, a blank name and a value
  that is not a text nor a list of texts. A polix older than the condition reports it as unknown, and under Codex,
  which has no event `skill`, it never holds, so a gate such as `when: { not: { started: "polix:build" } }` blocks
  every edit there. See [What polix observes](#what-polix-observes-and-finished).
- `finished`: a subagent type, or a list of them (all must hold), ended in this session, on this branch or on
  another one with the same HEAD commit, and the files of the scope of the entry did not change since. See
  [What polix observes](#what-polix-observes-and-finished).
- `finished_since_commit`: a subagent type, or a list of them (all must hold), last ended in this session on the
  commit HEAD points to now, on any branch, whatever changed in the files since. A commit, or any move of HEAD to another
  commit, stops it holding until the type ends again. See
  [What polix observes](#what-polix-observes-and-finished).
- `agents_are_running: true|false`: subagents of the session, of any type, are still running, the one that acts
  aside: on `subagent_stop` the subagent that stops does not count itself, so the last one to stop sees `false`. It
  holds on every event, a `pre_commit` included, so a commit or the end of a turn can wait until every subagent has
  ended. polix counts them from the starts and ends of subagents in its log, corrected on each `stop` and
  `subagent_stop` of Claude Code with the list of work still in flight it sends (see
  [What polix observes](#what-polix-observes-and-finished)). Any other value than `true` or `false` is a problem.
- `not`: a map of nested conditions; it holds unless every one of them holds (with one nested condition, it is its
  negation).
- `any`: a map of nested conditions; it holds when at least one of them holds. It may hold `not` and sit inside
  it; an empty `any`, or one that holds `contains`, is a problem.
- `changed_lines: N`, `changed_files: N` and `risk_score: N`: the measures of the change not committed yet reach
  `N`, a non-negative integer. See [Measures of the change](#measures-of-the-change).

An exception to an entry is a `not` in its `when`, or a condition in its `unless`. To let the agent write the plan
before any other edit, the gate leaves the plan itself out:

```yaml
vars:
  key:
    branch: "^([A-Z][A-Z0-9]+-[0-9]+)"
on:
  pre_edit:
    - when: { not: { path: "ai/plans/{key}-*.md" } }
      unless: { file: "ai/plans/{key}-*.md" }
      action:
        block: "There is no plan for {key}: ask the user to write it with /polix:spec"
```

Globs are relative to the root and use `/`: `*` stays inside a segment, `**` crosses segments, a pattern
without `/` matches the base name anywhere (`*.md`), and a leading `/` anchors it to the root, as in `.gitignore`
(`/polix.yaml` is the file of the root, not `examples/polix.yaml`).
Strings may use `{path}`, `{command}`, `{branch}`, `{changed_lines}`, `{changed_files}`, `{risk_score}`, `{commit}`,
`{subject}`, `{skill}`, `{root}`, `{abs_path}`, `{agent}`, `{session}`, `{actor}`, `{event}`, `{exit_code}` and the
variables, which cannot take those built-in names. `{root}` is the absolute path of the repository root and
`{abs_path}` the edited path as an absolute path (`pre_edit` and `post_edit`), both in the native form of the system:
drive letter and backslashes on Windows, forward slashes elsewhere; `{path}` stays relative with forward slashes.
`{agent}` is `claude` or `codex`, `{session}` the session id the agent gives, `{actor}` the main session or the type
of the subagent, and `{event}` the neutral name of the event, such as `post_edit`; all four hold on every event of
the agent. `{exit_code}` is the exit code of the command as a decimal integer, on `post_command` and `post_commit`.
When the agent does not give `{session}`, `{actor}`, `{agent}`, `{abs_path}` or `{exit_code}` they expand to an empty
text, never to `0`. A value never splits an argument of `run`. `{skill}` is the name of the skill
that starts, as it came and with the prefix of its plugin, on `skill`; the arguments of the skill have no
placeholder. `{commit}` and `{subject}` are the short hash and the subject of the commit just made
(`git log -1 --format=%h` and `--format=%s`) on `post_commit`.
`{path}` is only for `pre_edit` and `post_edit`, and `{command}` only for `pre_command`, `post_command`,
`pre_commit` and `post_commit`. `polix config check` rejects a placeholder written on an event that never gives it,
instead of expanding it to an empty text, with one problem per occurrence at the line of its entry:
`placeholder {commit} never expands on pre_edit (only on post_commit)`. It also checks the entries a shortcut expands
into on the event they expand into (`{path}` in a `check_on_stop` item is rejected). A problem of this kind never
suggests a newer polix. A file that wrote a placeholder on another event stops validating: move it to its events.
The new placeholders are unknown to an older polix, which suggests a newer one: set `requires` to the first release
after 0.14.0 when you use them.

### Measures of the change

The measure conditions look at the same files as `changed`: the diff against HEAD plus the untracked files not
ignored (every file, without a commit yet). An untracked file counts all its lines as added; a binary file counts as
a changed file with zero lines.

Each measure takes a non-negative integer and holds from that number up:

- `changed_lines: N` holds when the added plus deleted lines of the measured files are at least `N`.
- `changed_files: N` holds when at least `N` measured files changed, deleted and binary ones included.
- `risk_score: N` holds when the risk score of the measured files is at least `N`: the sum over the files of
  weight times log2(1 + added + deleted lines), rounded half away from zero. The weight of a file is the number of
  the first glob of `risk.weights` that matches it, in the order of the file, else 1; so a test of a critical
  folder can weigh less than the folder if its glob comes first.

On `post_commit` the measures and `changed` look at the commit just made instead: the diff of the commit HEAD points
to against its first parent, or against the empty tree for a root commit, so an uncommitted change of the working
tree counts in none. When polix cannot read that commit, `changed` and the three measures hold, the measure
placeholders show `?` and the call warns once: `polix cannot read the commit (<error>): changed, changed_lines,
changed_files and risk_score hold`.

A measure has no globs of its own: it measures the files of the nearest `changed`, the one in its own map, else
the one of the enclosing map (`any` and `not` nest maps), else the whole uncommitted diff, docs and plans included.
Write it next to a `changed`:

```yaml
on:
  pre_commit:
    - when:
        changed: ["*.go", go.mod, go.sum]   # scopes the measures below
        any: { changed_lines: 150, changed_files: 5, risk_score: 25 }
      unless: { finished: polix:reviewer }
      action:
        block: "Cambio de {changed_lines} líneas en {changed_files} ficheros (riesgo {risk_score}): revísalo con polix:reviewer"
```

`{changed_lines}`, `{changed_files}` and `{risk_score}` expand in every string of an entry to the measures over the
`changed` of its `when`, else the whole diff, so a message shows the numbers its thresholds compare. The diff is
read once per call, and only when a condition or a string needs it. When it cannot be measured (git fails), the
three conditions hold and the call warns once with the cause, as `finished` does not hold with an unknown content
hash: a broken git never skips a review. The placeholders then show `?`. The measures are those of the start of
the call: a `run` that rewrites files on the same event does not change them, as for `changed`.

`polix config check` reports a measure that is not a non-negative integer (a map with `at_least`, the old spelling, with
the hint to write the number alone), an empty `any`, and a weight with an empty glob or a negative number. A
`risk` or `risk.weights` that is not a map, a key of `risk` other than `weights`, and a weight that is not a number
stop the parse. Calibrate the thresholds and the weights with `polix risk`.

### Verbs

The `action` of an entry is a map with exactly one verb. Each verb has a short form, its value alone, and a long
form, a map:

- `block: <message>` blocks the event with a message for the AI (placeholders allowed). The long form is
  a map of `message: <message>` and `once: true`, and `message` is required. Valid on `prompt`, `pre_edit`,
  `pre_command`, `pre_commit`, `skill`, `stop` and `subagent_stop`; `start`, `subagent_start`, `post_edit`, `post_command`
  and `post_commit` already happened, so `polix config check` rejects it there.
- `run: <command>` runs a command from the root, without a shell (no pipes, redirections or globs). The command is
  a string, split on spaces into arguments and never given to a shell, or a list of arguments when one holds a
  space; placeholders are allowed in each argument, and `{path}` stays one argument. The long form is a map with
  exactly one of `command` (the same command) or `rules`, plus `message`, the text before the output of a failure
  (placeholders allowed), and `always`.
- `run` with `rules: changed` runs the checks of the deterministic rules whose scope matches the changed files
  (`rules: "{path}"` for one path); a failure names the rule ids, and a rules file that cannot be loaded fails it.
  On `post_commit` the changed files are those of the commit just made, and a commit polix cannot read fails the
  run (`The commit cannot be read: <error>`) instead of passing with no checks; its repeat is keyed by the commit
  (`rules changed@<short hash>`), so it never shares a pass with the same run on the files not committed yet.
  Each check runs with the first runner of `rules.run` whose glob matches it, grouped and rerun on failure as
  `polix rules check` does, so the failure names only the rules that fail; a check no runner matches runs as a
  program. On Windows, where a shebang does nothing, a `.sh` check runs with the `bash` of Git for Windows, found
  next to `git` (else a `bash` of the `PATH` outside the Windows folder, never the one of WSL), and a `.py` check
  with `py -3`, then `python3`, then `python`, skipping the aliases of the Microsoft Store; a missing interpreter
  fails the check naming it, and `polix doctor` reports it.
- `inject: <text>` injects a text for the AI (placeholders allowed). The long form is a map with exactly one of
  `file` (a file of the repository; a missing file injects nothing), `text` or `rules` (the rules whose scope
  matches a path, `rules: "{path}"`, each one as `- <id>: <description>`), plus `always`. Not valid on
  `stop` or `subagent_stop`, where the agent cannot receive context.
- `notify: <message>` shows a message to the user (placeholders allowed), the `systemMessage` of the answer of the
  hook, which the agent shows as `polix: <message>`; it never reaches the agent and spends none of its context. The
  long form is a map of `message: <message>` and `always: true`, and `message` is required. Valid on every event,
  but only after the entries that may block it: a blocked event shows the user no message, so `polix config check`
  rejects a `notify` followed in its event by a `block`, or by a `run` on an event where a run blocks (see
  [What polix config check reports](#what-polix-config-check-reports)). A message that expands to nothing shows
  nothing.
- `warn: <message>` tells the AI something without blocking the event: the message (placeholders allowed) is added
  unchanged to the context of the AI and shown to the user as `polix: <message>`. It has no long form. Not valid on
  `stop` or `subagent_stop`, where the agent cannot receive context, nor in `githooks`. A message that expands to
  nothing warns nothing.

`once` only goes in a `block` and `always` only in a `run`, an `inject` or a `notify`, both as booleans.

The verbs each event allows are one table, the same for every agent: only what Claude Code and Codex both support
on the event, so `polix.yaml` means the same in each (`workflow.EventVerbs`).

- `start`, `subagent_start`, `post_edit`, `post_command`, `post_commit`: `run`, `inject`, `notify` and `warn`.
- `prompt`, `skill`, `pre_edit`, `pre_command`, `pre_commit`: `run`, `inject`, `block`, `notify` and `warn`.
- `stop`, `subagent_stop`: `run`, `block` and `notify`.

`polix config check` reports any other verb as a problem at the line of its entry, naming the event, the verb, why
and the verbs the event allows.

A failing `run` answers with its `message`, a blank line, the line `<command> failed: <error>` (as `just test
failed: exit status 1`) and the last 15 lines of the output, indented (the failing rules and their output for
`rules`). When the output is longer, the line says how much it keeps, as `just test failed: exit status 1 (last 15
of 412 lines)`, so the AI knows it sees a part and can run the command to read the rest. What it does depends on
the event:

- On `prompt`, `skill`, `pre_edit`, `pre_command`, `pre_commit`, `stop` and `subagent_stop` it blocks, as a `block`
  does, and ends the evaluation of the event (up to the [loop guard](#loop-guard) on the two stops).
- On `start`, `subagent_start`, `post_edit`, `post_command` and `post_commit`, which already happened, it never blocks: the
  message and the
  output reach the AI as context, as feedback it acts on at once, and the log records an `inform` decision. A lint
  or a formatter on `post_edit` is feedback, not a gate.

A warning is a `warn`: the AI is told on every application, the user sees it, and nothing is blocked; an `inject`
tells the AI once and the user nothing. A notice for the person is a `notify`: the user is
told, and the AI neither sees it nor spends context on it. There is no mode to try an entry without
enforcing it: try a new gate in a branch, and read its decisions with `polix log` once it is enforced.

### How often each verb acts

- A `block` blocks every time its entry applies: a gate, which holds until its `unless` does. `once: true` makes it
  a reminder: it blocks the first attempt of an actor (the main session, or a subagent type) in a session on a
  content and lets the next attempt through. An edit inside the scope of the entry (see below) makes it block
  again, an edit outside does not, and another actor or a new session, which never saw it, is reminded on its own.
  A reminder is for a request the agent may rightly decline, such as checking whether the docs need an update;
  a gate that must hold has no `once`, since the agent would pass a reminder by trying again.
- A `run` is not run again once it passed in the session on the same content, on the same branch or on another one
  with the same HEAD commit: the second `stop` on unchanged files runs nothing, also after a `git checkout -b`. A
  new session runs it again, even on the same content; `claude --resume` keeps the session, and what passed in
  it. The repeat is
  keyed by what it runs, the expanded arguments joined by spaces (`rules` and the expanded target for
  `run` with `rules`), whoever's entry it is, so two entries that run `just test` share it and
  `{path}` in the command makes one key per path. A failing `run` runs again on the next event, and any edit makes
  it run again. `always: true` runs it every time, for a command whose result depends on more than the files of the
  repository (the network, the clock, a service).
- An `inject` reaches each actor once per session for each text it expands to, and an `inject` of `rules` each rule
  once per actor and session. It is due again after a `start` of the session (a new, resumed, cleared or
  compacted context), for every actor, and, for a subagent, after a `subagent_start` or the end of that subagent
  type in the session, since its run starts with a new context; the start of a subagent leaves the main session and
  the other types as they were. `always: true` injects it on every event. A text with a placeholder that changes on
  every event (`{command}`, a measure such as `{changed_lines}`) expands to a new text each time, so it is injected
  every time its value changes; `{path}` gives one inject per path. On `start`, `skill`, `subagent_start` and `post_commit`
  every `inject` acts every time, so `always` has no effect there, and `post_commit` writes no `injected` observation.
- A `notify` reaches the user once per session for each entry and each text it expands to, whatever the actor: the
  user is one person, so a subagent or another actor does not show it again, and neither does a `start`, a
  compaction or the end of a subagent. Each notice shown is logged as a `notify` decision with its text, and
  `polix log` lists it. A placeholder that changes its text makes a new notice. `always: true` shows it every
  time its entry applies, and on `post_commit` every `notify` shows every time, with no `notified` line written.
- A `warn` acts every time its entry applies, with no state in the log: each warning is logged as a `warn` decision
  with its text.

A verb that does not act because of these rules is logged as a `skip` decision of its entry and never blocks.
When the log cannot be read, a `run`, an `inject`, a `notify` and a `block` with `once` act every time, and the call
warns once with the cause. On `stop` and `subagent_stop` the [loop guard](#loop-guard) cannot count, so it lets the agent
stop.

The scope of an entry is the set of files the `changed` of its `when` names (the nearest `changed`, as the measures
take it), or the whole tree when it names none. `finished` and a `once` block compare only the files of that scope:
an edit of `README.md` or `docs/` keeps a review of `changed: ["*.go"]` and a reminder already given. Name in
`changed` every file the subagent reviews: `go.mod` is not `*.go`.

### What polix observes, and finished

polix does not keep facts declared by the workflow. It writes to the `observed` list of the line of an event only what
the workflow, or the evidence, asks about, each with the line of the entry, a key and one outcome, within the session,
the agent, the actor, the event and the branch of its line. The observations about a content that are read by branch,
a `finished` with a content hash, a `passed` and a `blocked`, are read by the `head` of their line, the commit HEAD
pointed to when the call learned it, left out when the repository has no commit yet, and so is a `snapshot`, so its
`post_command` sees HEAD moved; no observation carries a `head` of its own. A `snapshot` also carries `refs`, what git
moves without HEAD (the commit of `refs/stash` and an operation stopped halfway), when there is one. A `blocked` of a
stop whose runs changed the content before the block also carries `before`, the content hash the event started from,
which the [loop guard](#loop-guard) chains its blocks through. Every line of an event of a subagent also carries
`agent_id`, the id the agent gives that subagent, left out when it gives none (Codex, an older Claude Code) and on the
lines of the main session, so two subagents of one type are told apart; the `ended` of a subagent the log had open is
the exception, since it is about another subagent than the one that acts: its key is the type of that subagent and,
when it has one, a space and its id:

- `finished`: a subagent ended and the answer to its `subagent_stop` did not refuse. It is written, with the
  content hash and the subagent type as key, when a `finished` or a `finished_since_commit` of the workflow names
  that type; polix observes it
  by itself, so no entry on `subagent_stop` is needed. Without a content hash it is written for any subagent when
  the workflow has an `inject` that acts once, so the inject reaches its next run, or uses `agents_are_running`
  (`check_on_stop` included, whose items wait by default), so the subagent stops counting as running; a subagent the
  loop guard let through gets this line too, never one with the hash. A refused `subagent_stop` writes nothing: the
  subagent goes on.
- `passed`: a `run` of polix passed, with or without `always`, on a content that did not change while it ran; the
  key is what it ran and the hash is the content it saw. A run that rewrote files (a formatter) or ran with an
  unknown hash writes none. These lines show which checks were green on each content.
- `blocked`: an entry with `once: true` blocked, or any entry blocked a `stop` or a `subagent_stop`, with the
  content hash: the memory of the reminders and the count of the loop guard. The key is what a failing `run` ran,
  empty for a `block`.
- `injected`: an `inject` that acts once reached the AI, keyed by its entry and the text, file or rule it injected,
  without hash. On `prompt`, an inject followed by a block that rejects the prompt writes none, since the AI never
  sees that prompt; on the other events an inject before a block reaches the AI with the block and counts.
- `started`: a session started, resumed, was cleared or was compacted, on `start`, with the `source` the agent gives
  (`startup`, `resume`, `clear` or `compact`) as key, empty when it gives none, or a subagent started, on
  `subagent_start`, with its type as the actor, or a skill started, on `skill`, with the skill name as it came as
  key, without hash, written on every skill start whose call does not block, whether or not an entry acted on
  it, and never when the call blocks. The lines of `start` and `subagent_start` are written only when the workflow has an `inject` without `always` on
  an event other than `start`, `skill` and `subagent_start` (one that acts once, an `inject` of `rules` included),
  `requirements` or `agents_are_running`. The line of `start` makes the once-only injects due again for every actor;
  the line of a subagent only for its type.
- `ended`: a subagent the log had open was missing from the list of work in flight that Claude Code sends on a
  `stop` or a `subagent_stop` (its `background_tasks`), so it ended without its end reaching polix, as an
  interrupted one does; its key names the type of that subagent and its `agent_id` (the type, and a space and the id
  when it has one), without hash.
- `notified`: a `notify` without `always` reached the user, keyed by its entry and the text it expanded to, without
  hash. The events of one hook call give one answer, and a blocked one shows the user no message, so it is written
  only when the whole call does not block, by its last event: the notice of the `pre_command` of a commit whose
  `pre_commit` blocks is logged as not shown and stays due, and shows again on the next call. Within one call a
  notice shows once: the second path of an edit of several does not show it again. Nothing makes it due again in
  the session. A line that cannot be appended leaves the notice due again, never an error of the call.
- `snapshot`: a command is about to run and the workflow watches the edits, with the content hash before it and, as
  key, the `tool_use_id` of the call or else the command line. Its `post_command` compares it with the content after
  the command (see [Files a command changed](#files-a-command-changed)); no condition reads it.
- `watched`: a `post_command` found the `snapshot` of its key and compared it, with the same key and without hash,
  so a later `post_command` of the same key does not compare that snapshot again.

`finished: <subagent>` (or a list, all of them) holds when the latest `finished` line with a hash of that type in
the session, on the current branch or on the same HEAD commit, has a content equal to the current one on the scope
of the entry:
the files that differ between its tree and the current tree, if any, are all outside the scope. So a review of the
Go code survives an edit of the docs, and any edit of a Go file asks for a new one. It never holds for another
type, nor without a known content hash, nor when the `subagent_stop` of the subagent was refused: a subagent the
loop guard let through after its blocks did not finish, and the `finished` line without hash it may get is never
read by the condition. A tree git no longer has (pruned by `git gc`) or a comparison that fails counts as changed,
with a `warn` decision that names the error: the gate asks again.
`finished_since_commit: <subagent>` (or a list, all of them) holds when the latest `finished` line with a hash of
that type in the session, on any branch, has as its `head` the commit HEAD points to now. It ignores the scope of the
entry and never compares the content, so an edit of any file after the subagent ended keeps it holding, and a commit,
a reset or a checkout of another commit makes it stop until the type ends again; a move back to the recorded commit
makes it hold again, and so does a branch made on it, unless the type ended on another commit in between. It never holds without a known HEAD (a repository without commits), for a
line without hash, nor for a subagent whose `subagent_stop` was refused or let through by the loop guard. Use it to
release a gate for the work a subagent did on this commit, such as a build, and `finished` where the gate must see the
content. polix observes the end of the types it names as it does for `finished`, with the same line. Trust moves to the
subagent: a change made by hand after it ended is let through until the next commit.
Only the lines of the session count, since a hook reads only the file of its session (see [State](#state)): a
review or a check that passed in another session does not, even on the same branch and content, so a new session
asks for them again, and `claude --resume`, which keeps the session, keeps them. Within the session, a line counts
when it was written on the current branch, or when its `head` is the current HEAD commit, both known: a branch
made with `git checkout -b` sits on the same commit, so the review, the checks that passed and the reminders given
before it still count there, and only an identical content on the scope carries over, since the
tree is still compared. A branch on another commit does not see them. On the same branch a line keeps counting
after a commit moves HEAD, so a reviewed change committed in two parts asks for no second review. A detached HEAD,
whose branch is empty, sees the lines written on a branch at the same commit, and the lines written on a detached
HEAD match each other. A line without `head`, written by an older polix, and a repository without commits, whose
HEAD is unknown, match only by branch. The same holds for the repeat of `run` and for a `once` block.

`agents_are_running` counts the subagents of the session still running, from these lines: a `started` of a
subagent opens one; its `finished`, or an `ended`, closes it, the one of its `agent_id`, or, on the lines without
one (Codex, an older Claude Code or polix), the oldest open one of its type; and a `started` of `start` whose key is
not `compact` (a new session, a resume, a clear, or a start without `source`) closes every one, while a compaction
keeps them, since background subagents survive it. A subagent that is interrupted may never report its end, so on
each `stop` and `subagent_stop` that carries `background_tasks` polix reconciles the log with it, when the workflow
uses the condition: every subagent the log has open and the list does not name, the one that acts aside, gets an
`ended` line before the entries run, and the condition of that call reads the list itself, every task of type
`subagent` counting as running whatever its `status`. A `background_tasks` that is missing or does not decode
counts as absent: the call decides by the log alone and writes no `ended` line. The subagent that acts never counts
itself, found by its `agent_id`, or by its type without one. A log that cannot be read counts as no subagent
running, with the warning of [State](#state).

Only what polix sees by itself counts: its own runs and the end of a subagent. A command the AI runs never counts
as passed, green or not, and its `snapshot` only records the content before it, not what it ran nor its result:
its text does not prove what ran (an alias, another folder, a
wrapper), a command sent to the background reports success before it ends, and the command may change the files it
checked. A check that must hold is a `run` of polix; the repeat of `run` already spares the AI a second run on a
content polix saw green, and the order of the entries, with the single stop rule, keeps a later gate from running
before a failing check.

### What polix config check reports

`polix config check` rejects unknown events, conditions, verbs and keys (inside `action`, `run`, `inject`, `block`,
`notify` and `vars` too), an entry without `action`, an `action` without a verb or with two, a verb the event does
not allow (see [Verbs](#verbs)), a `run` without exactly one of `command` and `rules`, an `inject` without exactly one
of `file`, `text` and `rules`, a `block` or a `notify` without `message`, a `once` or `always` that is not a boolean or sits in the
wrong verb, `contains` inside `any`, variables and placeholders that are not defined, placeholders and conditions on
events where they never hold, so a typo never turns into an entry that silently stops applying. It also rejects an entry that
never runs: one that follows, in the same event, a `block` without `when`, `unless` or `once`, which blocks every
time and ends the evaluation (see [How the entries of an event are evaluated](#how-the-entries-of-an-event-are-evaluated)).
The problem is at the line of the later entry, as `never runs: the entry of line M always blocks the event`, and an
entry expanded from a shortcut is named by its shortcut. `stop` and `subagent_stop` are left out, since the
[loop guard](#loop-guard) lets the later entries run after `stop_retries` blocks. It rejects too a notice that a
later gate could swallow: a `notify` followed in its event by an entry that may block it, a `block` or a `run` on an
event outside `workflow.Informed` (all but `start`, `subagent_start`, `post_edit`, `post_command` and `post_commit`), on every event,
the two stops included. A blocked event shows the user no message, so the notice would be lost whenever the gate acts.
The problem is at the line of the `notify`, naming the line of the first such entry and asking to move the notice
after it or into its message. It never reads the rules: `polix rules check` validates them.
It also rejects the problems of the shortcuts of [Guardrails](#guardrails).

With problems, it prints to stderr a report with the section Workflow (titled with the workflow file), each problem a
`fail` line, and a count line at the end. The hint that the problems may come from a newer polix is the `→` line below
the last problem. The exit code is 1. A valid workflow prints `ok: polix.yaml` to stdout, and without a polix.yaml
`ok: no polix.yaml (only the built-in protections apply)`.

### Names of the old vocabulary

Earlier builds of polix used other names, and only the new ones are accepted. `polix config check` reports each old name
with its line and its new spelling: the events `session_start` (`start`) and `turn_stop` (`stop`), the keys of an entry
`if` (`when`), `why` (a comment of YAML), `mode` (`warn` is an `inject`, a failing `run` on `post_edit` or
`post_command` already informs, `audit` has no replacement), `deny` and `require` (`block`), `allow` (a `not` in `when`,
or `unless`), `run` and `context` at the level of the entry (now `run` and `inject` inside `action`) and `record`
(`finished`), the condition `done` (`finished: <subagent>`) and a measure written as a map of `at_least: N` (the number
alone), also inside an old `if`, all in the same pass. The entries of an old event are checked as those of its new name.
Three top-level keys were renamed too: `protected` is now `guardrails.protected_files`, `base` is now `base_branch`, and
the key of the loop guard, `max_stop_blocks` and then `max_stop_retries`, is now `stop_retries`; each old one is
reported as an unknown key with its new spelling (`unknown key "max_stop_retries": use stop_retries`), without the hint
of a newer polix. So is the shortcut `run_on_stop` of `guardrails`, now `check_on_stop`
(`unknown key "run_on_stop" in guardrails (<the shortcuts>): use check_on_stop`). Lines of the kinds `fact`, `injected` and `stop_block` written by those builds stay
in the log, are ignored by every condition and are shown by `polix log` with their kind (and the name of a `fact`):
after the upgrade, the reminders, the injects and the loop guard start from zero.

### How the entries of an event are evaluated

One hook call may produce several events: an edit of several paths gives one `pre_edit` per path, and a command
with a `git commit` gives `pre_command` and `pre_commit`, a successful one gives `post_command` and `post_commit`,
and a `post_command` may add a `pre_edit` and a
`post_edit` per file the command changed (see [Files a command changed](#files-a-command-changed)). Each event is
answered on its own and the answers are merged: the call blocks when any of them blocks, with the reasons of all of
them.

For every event the [protections](#protections) come first, before any entry is read: the protection of the
state, then, with a valid `polix.yaml`, `protected_files` and `forbidden_commands`, also on the edits of files git
ignores; the first that denies ends the evaluation. Then, unless the edit or commit is outside the repository, the
entries of the event run one after the other, in the order of the file, never in parallel. The shortcuts
`protected_branches` and the lifecycle shortcuts but `check_on_save`, which expands into `githooks`, are already
entries by then, before the entries written in `on` (see [Guardrails](#guardrails)). An entry whose `when` does not hold, or whose `unless` holds, is
skipped; one that applies carries out the verb of its action, unless the repeat rules of [How often each verb acts](#how-often-each-verb-acts)
skip it. A `run` waits for its command to finish before the next entry starts, so a `stop` takes the sum of
its runs, all of them bounded by the budget of 10 minutes of the hook call (see
[Known limits](#known-limits)).

One rule ends the evaluation, whatever the verb: the first entry that actually blocks, a `block`
or a failing `run` on an event where it blocks, and not let through by the [loop guard](#loop-guard). The entries
after it never run;
those before it already acted, so the texts of an `inject` before the block reach the agent with it and count as
given. On `prompt` the rejected prompt never reaches the AI, so an `inject` before the block is not counted as given
and acts again on the next prompt. A `warn` before the block reaches the agent after its reasons, but when the block
refuses a prompt, on `prompt` or on the `skill` it types, it never reaches the AI and is not logged; a `warn` after the block never runs.
Everything else goes on to the next entry: an `inject`, a `notify`, a `warn`, a skipped verb, a passing `run`, a failing `run` on
`start`, `subagent_start`, `post_edit`, `post_command` or `post_commit`, and a block the loop guard let through.

The trade-off is one failure per answer: when the lint and the tests of a `stop` both fail, the agent gets the
lint first and the tests on its next attempt. The order of the file is the priority, so put first the gate whose
failure makes the later ones pointless, and the cheaper one when it does not matter. The repeat of `run` keeps the
extra turns cheap: on the next attempt the checks that passed on the same content do not run again.

What a block does depends on the event:

- `pre_edit`, `pre_command`, `pre_commit`: the tool call is denied and the agent receives the reasons. A `pre_edit`
  of a file a command changed already happened, so its block puts the file back and refuses the command (see
  [Files a command changed](#files-a-command-changed)), logged as `deny`.
- `prompt`: the prompt is rejected before the agent reads it.
- `stop`, `subagent_stop`: the main session, or the subagent, may not end its turn and receives the reasons to
  act on them, up to the loop guard.
- `start`, `subagent_start`, `post_edit`, `post_command`, `post_commit`: they already happened, so nothing blocks there: `block`
  is rejected by `polix config check`, and a failing `run` reaches the agent, or the subagent that starts, as
  context, logged as an `inform` decision.

The `stop` of this repository shows it. Its `guardrails.check_on_stop` has two items, golangci-lint over the
module and `go test ./...`, which expand into two plain `run` entries of `stop`, each with a `when` on the files it
depends on. When the agent ends a turn after changing a Go file:

1. golangci-lint runs. When it fails, the turn is blocked with its output and the evaluation ends: the tests do not
   run on code that does not pass the lint.
2. The agent fixes the lint and ends its turn again. The content changed, so golangci-lint runs again; it passes,
   polix writes a `passed` line for it, and `go test ./...` runs. When the tests fail, the turn is blocked with
   only their output.
3. The agent fixes the tests and ends its turn. The fix changed the content, so both run again, pass and write their
   `passed` lines; the turn ends.
4. A later `stop` on the same content runs nothing: both runs are skipped, logged as `skip` decisions.
   If the agent ends its turn again without changing anything after a failure, the failing run runs again, since
   only a run that passed is spared, until the loop guard lets it stop after the third block.

### Loop guard

Every block of `stop` or `subagent_stop` (a `block`, with or without `once`, or a failing `run`) writes an
observed `blocked` line and counts for the loop guard: after `stop_retries` blocks (1 by default) of the same entry, on the
same event, in the same session, by the same actor and on the same content hash, the agent may stop and the log
records a `loop_guard` decision. A block let through by the guard does not end the evaluation, so the next entries
run, and a subagent let through does not count as `finished`: when the workflow has an `inject` that acts once it
gets a `finished` line without hash, so its next run gets those injects again, and the condition never reads it.
Counting per entry keeps several pending blocks from using up the guard of each other, and subagents never use
up the guard of the main session.
A `run` whose command writes files the tree does not ignore (a coverage report, a build output) leaves a new content
hash on every stop, so the blocks of that stop never meet on one hash: those of the `run` itself when it fails, and
those of any later entry that blocks. When the runs of a stop changed the content before a block, its `blocked` line
also carries `before`, the content hash the stop started from, that is, the content the agent left, and the guard
chains the blocks through it: a block counts with the earlier ones of its entry when the content its stop started
from is the one a previous block of the chain ended on, that is, when the agent changed nothing in between. Such a
block is let through after `stop_retries` blocks on a content the agent left alone. When the runs of the
stop changed the content, a block let through writes its `blocked` line too, once the entries of the stop are done,
with the content they ended on, so the next
stop with nothing changed is let through as well, a `block` with `once` included, even when a later `run` of the
stop wrote files again; an edit of the agent breaks the chain and the entry blocks again. The warning names `stop_retries`, whatever the stops let through.
When the log cannot be read, or the block cannot be written to it (a read only state folder), the guard cannot
count: it fails open, lets the agent stop with a warning and records a `loop_guard` action when it can. The line of a
stop is appended once the answer is known, so a stop whose line cannot be appended is let through the same way.

## The gates of git: githooks

The events of `on` are those of the AI: `on.pre_commit` only runs when polix recognises a `git commit` in a command
line of the agent, so the commits of people, of an IDE, or of the agent through a form the parse misses are not
gated by it. The section `githooks` of `polix.yaml` holds the gates git itself runs, on every commit, whoever makes
it: git does not tell a person from an agent, and neither does `githooks`.

```yaml
vars:
  key:
    branch: "^([A-Z][A-Z0-9]+-[0-9]+)"
githooks:
  pre_commit:
    - when: { changed: "secrets/**" }
      action:
        block: "Secrets are never committed"

    - when: { changed: "*.go" }
      action:
        run:
          command: go vet ./...
          message: "Fix go vet before committing"
  commit_msg:
    - when: { branch: "^[A-Z]+-[0-9]+" }
      unless: { message: "^{key}: " }
      action:
        block: "Start the message with the key of the ticket: {key}: {message}"
```

What git runs. `polix install` writes two hooks into the local git configuration of the repository (`.git/config`,
never `~/.gitconfig`), also without `githooks` in `polix.yaml`, so the gates apply as soon as they are written:

```
hook.polix-pre-commit.event   = pre-commit
hook.polix-pre-commit.command = polix githook pre-commit
hook.polix-commit-msg.event   = commit-msg
hook.polix-commit-msg.command = polix githook commit-msg
```

git 2.54 and later run the hooks declared in their configuration, without a script in `.git/hooks`, next to the
ones there; `git hook list pre-commit` names them. The names are not the events because git forbids a hook named
as an event. The command is plain `polix`, found on the `PATH` like the hooks of the agents: an absolute path would
depend on the machine. A second install leaves one event per hook, `polix uninstall --githooks`, or
`polix uninstall` of both agents, removes both sections and keeps every other key, and `polix doctor` warns, never
fails, when git does not list them. A hook disabled with `hook.polix-pre-commit.enabled=false`, which
`git hook list` names as `disabled<TAB>polix-pre-commit`, stays disabled: install never touches `enabled`, and both install and `polix doctor` warn that it is disabled in the
git configuration, without blaming the version of git.

The checks that only run a command on every commit are written as items of `guardrails.check_on_save` (see
[Guardrails](#guardrails)): each expands into an entry of `githooks.pre_commit` with `run`, before the entries written
there, and is checked with the vocabulary of `githooks`, its problems named `guardrails.check_on_save`.

Installed on every session start. `.git/config` is not committed, so declaring `githooks` is enough for each person
who works on the repository with the AI to have the hooks: a `polix.yaml` with at least one entry in `githooks`, or
an item of `guardrails.check_on_save`, expands, with nothing more to write, into one more entry first in `start`,
before the shortcuts and the entries written there, at the line of the first event of `githooks` with entries, or of
the first item of `check_on_save` when the file has no `githooks`:

```yaml
- action:
    run:
      command: polix install --githooks
      message: "The hooks of git of githooks are not installed, so the gates of githooks do not apply to the commits:"
      always: true
```

`polix install --githooks` writes only the two hooks of git, without asking, and prints only what changed, so the
run is quiet once they are there. It runs with `always`, on every session start and not only until it passed on
the content, so it puts back hooks removed by hand, and a `run` of `start` never blocks: when it fails, as with a
git older than 2.54, which does not run the hooks of its configuration, its message and the failure reach the AI
at the start of the session, so it knows the gates of git do not apply. A hook a person disabled
(`enabled=false`) is no failure: the run passes and the hook stays disabled; `polix doctor` warns about it.
`polix graph` draws it in `start` as `from githooks`, and the entries of `githooks` in a subgraph
`githooks.<event>` after the events; `polix config fmt` never writes it, and there is no key to turn it off:
removing the entries of
`githooks` and the items of `check_on_save` does. A person who never opens a session of the AI in the repository gets the hooks with `polix install`.

The events. `pre_commit` runs before the commit is made, and `commit_msg` once its message is written; git runs no
other event of `githooks`. `polix githook <pre-commit|commit-msg> [file]` loads `polix.yaml` and evaluates the
entries of the event in file order, as those of `on`: an entry applies when its `when` holds and its `unless` does
not, and the first entry that blocks ends the evaluation. It exits with 0 to let the commit go on, or with 1 to
abort it, with each line of its reasons on stderr prefixed `polix: `, such as
`polix: Secrets are never committed`.

The vocabulary is small and its own, checked by `polix config check` at the line of each entry:

- Verbs: `block`, with its message (short, or a map of `message`), which aborts the commit; and `run`, with a
  command (a string split on spaces, or a list, never run through a shell) and an optional `message`. `inject`
  and `notify` have nobody to reach, and `once`, `rules` and `always` are rejected: githooks keep no log.
- Conditions: `branch`, a regular expression of the current branch (`""` on a detached HEAD); `changed`, a glob or
  a list of them of which one matches a file staged for the commit; and, only in `commit_msg`, `message`, a regular
  expression or a list of them of which one matches the first line of the message. A list holds when one item
  matches; a negation is written in `unless`. `any`, `not` and every other condition are rejected.
- Placeholders: `{branch}`, `{message}` (the first line of the message, only in `commit_msg`), `{root}` (the absolute
  path of the root of the repository, in the native form of the system, one argument of a `run` whatever it holds)
  and the variables of `vars`, in the messages and the command of the verbs and in the patterns of `changed` and `message`. In the
  regular expressions of `message` their values are matched literally: on branch `fix/c++`, `^{branch}: ` matches
  `fix/c++: ` as written. Once `githooks` has an entry, a variable cannot be named `message`; without entries the
  name stays valid, so `{message}` in `on` keeps expanding such a variable.

The staged files are the index against HEAD, every file of the index on a repository without commits, deleted
files included: a file modified and not staged does not make `changed` hold. git gives the hook the index of a
`git commit -a` or of a commit of some paths, and polix reads that one.

The first line of the message is taken as git commits it: the lines that start with the comment character of git
(`core.commentString`, else `core.commentChar`, else `#`; `auto` reads as `#`, since only git knows the character
it picks) and everything from the scissors line (`# ------------------------ >8 ------------------------`, which
`git commit -v` writes) on are removed, and so are the blank lines before it and the blanks at its end. The merges,
the reverts and the other messages git writes get no special treatment: an entry lets them through with `unless`,
as `unless: { message: "^(Merge|Revert) " }`.

No log. `polix githook` writes nothing to `<git-dir>/polix`: every `run` runs on every commit, from the root of the
repository, with no time limit and its output live in the terminal of the commit; when it fails, polix prints its
`message` and the line `<command> failed: <error>`, and aborts the commit. A slow `run` slows every commit.

When it lets a commit go. Without `polix.yaml`, without entries for the event or outside a repository, `polix
githook` exits with 0 and prints nothing. A `polix.yaml` that cannot be used (broken YAML, a problem, a newer
`requires`) aborts every commit, with its problems, until it is fixed.

Bypasses. `git commit --no-verify` skips both hooks, and `git -c hook.polix-pre-commit.enabled=false commit` one
of them; the agent can do it too, so a `forbidden_commands` pattern keeps it to people:

```yaml
guardrails:
  forbidden_commands:
    - pattern: "git*--no-verify*"
      reason: "The hooks of git are not skipped: fix what they block"
    - pattern: "git*hook.polix-*"
      reason: "The hooks of git are not skipped: fix what they block"
```

How it differs from `on.pre_commit`. The events of the AI never evaluate `githooks`, and `polix githook` never
evaluates `on` nor `guardrails` (`protected_branches` stays a gate of the AI): both may be written, and a commit of
the agent meets both, `on.pre_commit` first. `on.pre_commit` has the whole vocabulary of `on` (the actor,
`finished`, the measures, `inject`), but only sees the commits it recognises; `githooks` sees every commit, with
`branch`, `changed` and `message` alone.

## State

One file per session of the agent, `<git-dir>/polix/sessions/<name>.jsonl`, one JSON object per line, only written
by polix. The file of a session holds the line of each of its events, those of its subagents included, which carry the
session id of the main session. Its name is the session id as it is when the id is made only of `A-Z`, `a-z`, `0-9`,
`.`, `_` and `-`, has at most 128 characters and is not only dots; otherwise it is the lowercase hex sha256 of the
id, so an id never reaches a path with a separator, `.` or `..`. Each line is written with one append, without a
lock: the main session and its parallel subagents append to the same file. The lines of the events of one hook call
are appended when the call ends, in the order of its events, once its answer is known.

A hook reads only the file of its own session, for every verb and condition: what another session wrote never
counts, `finished` and the repeat of a `run` included, so a new session starts from an empty state and runs its
checks and asks for its reviews again, even on the same content. To keep the state of earlier work, resume that
session (`claude --resume`) instead of opening a new one; a version of the agent that gave a resumed session a new
id would start it from an empty state. An event without a session id writes nothing and reads no state: it acts as
when the log cannot be read, with the warning of a log polix cannot use. The single log of earlier releases,
`<git-dir>/polix/log.jsonl`, is ignored by the hook and by `polix log`, and left on disk: remove it by hand when its
history is no longer wanted.

`polix log` prints the sessions each whole and in file order, ordered by their last activity (the latest `at` of
their lines), the most recent last. By default it shows only the last
session. `-n` (`--tail`) counts sessions, 1 by default, and a value below 1 is an error that points to `--all`;
`--all` shows every session, and `--all` with `-n` is refused. `--session <id>` shows only the session whose id equals
the value, else the only one whose id starts with it: no match and several matches (their ids sorted) are errors, and
so is an empty value or `--session` together with `-n` or `--all`. `--json` prints only the lines of the chosen
sessions exactly as they are in the files, one JSON line each, in the same order and without headers. Without it,
`polix log` prints a borderless table with the header row `TIME`, `SESSION`, `EVENT`, `ACTOR`, `ACTIONS` and
`OBSERVED` and one block per line of the log, in file order. The columns are separated by two spaces and padded to their
widest value, with no blank lines and no trailing spaces. The first row of a block holds `TIME` (the `at` in the local
time zone as `2006-01-02 15:04:05`, or as it is when it does not parse), `SESSION` (the first 8 characters of the id),
`EVENT` and `ACTOR`; the rows that follow leave those columns empty and hold the rest of its actions and observations,
one per row. Each element of `ACTIONS` is `<action>: <values>`: the values are the outcome (left out for an `inject`
that `injected`, a `notify` that `notify`, a `block` that `block` and a `deny` that `deny`), then the key or else the
first line of the reason, then, on a `run`, its duration, as `300ms` under a second and else in seconds with one
decimal, truncated (8450 ms is `8.4s`). Each line of `ACTIONS` is cut to 44 characters, the three dots included. Each
element of `OBSERVED` is `<outcome>: <key>`, or the outcome alone. A line of an old kind (`fact`, `injected` or
`stop_block`) shows in `ACTIONS` as `<kind>: <fact, rule or key>`. The table leaves out `snapshot` and `watched`, an
observation that repeats an action of its line (`passed` after a `run`, `injected` after an `inject`, `blocked` after a
`block` or a `run` that blocked, and `notified` after a `notify`) and every event left with nothing to show; with
nothing left in any line, neither the table nor `--json` prints anything and the exit is 0. Before a key or a reason
goes in a cell its line breaks and tabs become spaces, the runs of spaces become one and every other control character
is removed, so no escape code of the log reaches the terminal. On a terminal that allows colors the name of each action
takes the color of its outcome (red for `block`, `deny` and `loop_guard`, green for `passed`, `injected` and `notify`,
dimmed for `skip`) and `OBSERVED` is dimmed; on a pipe, in a file, in CI and with `NO_COLOR` the output is plain text.
The input of the event is not in the table: `--json` shows it.

Each line is the record of one event of the agent, an event line: what the event was, what polix did with it and what
polix noted by itself on it, written once the event is evaluated and only when something acted or was observed on it, so
an event where nothing acted leaves no line. It is one JSON object with these keys, in this order, the empty ones and
the lists with nothing left out:

- `at`: the time the evaluation of the event started, RFC 3339 with the offset of the clock. Each event of a call has
  its own, though every line of the call is appended when it ends.
- `agent`, `session`, `event` and `actor`, and `agent_id`, the id the agent gives the subagent that acted, only on the
  line of an event of a subagent whose agent gives one (Codex and an older Claude Code give none, and then the lines pair
  by the type of the subagent).
- `branch`, `head` (the commit HEAD pointed to when the call learned it, left out when the repository has no commit
  yet) and `hash` (the content hash at the start of the event, only when the call already computed it, since computing
  it costs a pass over the whole tree).
- `input`: the data of the event that applies, each text cut to 200 characters, the three dots included: `command` and
  `tool_use` on `pre_command`, `post_command`, `pre_commit` and `post_commit`; `path` on `pre_edit` and `post_edit`;
  `skill` on `skill`; `prompt` on `prompt`; `source` on `start`.
- `actions`: what an entry of the workflow or a protection did with the event, the evidence of the process each change
  followed. Each is an object with `line` (the line of the entry in polix.yaml, left out for a protection built into
  polix), `action` (the verb of the entry, `builtin` for the protection of the state and for a command whose changes
  polix did not evaluate, after HEAD, the stash or an operation of git moved or past 25 paths,
  `guardrails.protected_files` or `guardrails.forbidden_commands` for those protections, `invalid` for an invalid
  workflow, `message` for a message for the user a blocked event did not show, and `finished` for the end of a subagent
  it could not observe or a tree it could not compare), `outcome` (`block`, `deny` for a protection, `inform`, `notify`
  for a notice shown to the user, `warn`, `skip`, `loop_guard`, `injected` for an `inject` that reached the AI and
  `passed` for a `run` that passed) and `reason`, and may carry `key`, what the action acted on, and `duration_ms`.
  The `key` of a `run` that ran is the key of its repeat (the command line, or `rules` and the expanded target) and its
  `duration_ms` the milliseconds it took, truncated, 0 included, and for a `run` of rules the sum of its checks; a
  `run` skipped for having passed already has neither. The `key` of an `inject` is the file, `rules` and the expanded
  target, or the expanded text cut to 32 characters, the three dots included. An `inject` records `injected` whether it
  acts once or always, but not when the answer to a `prompt` refuses, since the AI never sees it.
- `observed`: what polix saw by itself and the workflow asks about, the memory of the session. Each is an object with
  `line`, its `outcome` (`finished`, `passed`, `blocked`, `injected`, `started`, `notified`, `snapshot`, `watched` or
  `ended`), its `key` and, for the outcomes about a content, its `hash`, plus the `refs` on a `snapshot` and the `before`
  of a `blocked`; see [What polix observes](#what-polix-observes-and-finished). Nothing else is recorded: an edit of
  the AI leaves no observation, a command leaves at most its `snapshot` and `watched`, when the workflow watches the
  edits, and the end of a subagent no `finished` names leaves none when no `inject` acts once and nothing uses
  `agents_are_running`.

The queries of the memory of the session (the repeat of a `run`, the reminders of a `block` with `once`, `finished`, the
loop guard, the once-only injects and notices and the subagents still running) read the observations of the event lines
only. A line written by an earlier polix is a legacy line: a flat object with the key `kind` (`decision`, `observed`,
`fact`, `injected` or `stop_block`) and the fields of one action or one observation. It stays in the file, is shown by
`polix log` (with its kind, and the name of a `fact`) and is ignored by every query, so a session that mixes an old and a
new polix starts its memory empty: the reminders, the injects and the loop guard start from zero.

The reason of an entry is capped at 8 KiB and each line kept from the output of a `run` or a check at 500 bytes,
both marked where cut, so no line of the log nears the read limit of 4 MiB.
A line over that limit (written by hand, say) is skipped when the log is read, and `polix log` says how many
lines it skipped; the entries around it still count.

The content hash is the git tree the working tree would produce with everything staged (untracked files included,
ignored ones excluded), computed on a copy of the index with `git write-tree`, also in a repository with no
commit nor index yet.
The copy keeps the time of the real index, so git still compares the content of the files changed in the same tick
as it; a hash costs about 25 ms on this repository, mostly the start of two git processes.
The tree stays in the object database of git, so polix later lists the files that differ between the tree of an
observed line and the current one (`git diff-tree`) and matches them against the scope of the entry with the globs
of polix: an edit outside the scope keeps a `finished` or a reminder, any edit inside it makes them ask again,
without anyone invalidating anything.
It is computed only when something needs it. Each `run` computes it before it runs, `always` included, and again
after it passes when the first was known, so `passed` is written only when the run did not change the content;
anything that needs it after a run computes it again, since a run may rewrite files. A `once` block and the loop
guard compute it, and `finished` only when a `finished` line of that type exists. When the workflow watches the
edits, every command computes it before it runs and, when it has a `snapshot`, again after it; putting back a
protected file counts as a run, so the hash is computed again after it. An `inject`, a `notify`, a `started`, a
`notified` and an `ended` line never compute it.
When it cannot be computed (an unreadable file, a broken index), nothing that needs it is observed nor holds:
`finished` does not hold, a `run` is not skipped, a `once` block blocks, and the hook warns with the cause. The loop
guard still counts the blocks of a stop made without a hash, as one content, so the agent can always stop.

## The plugin and the hooks: polix install

`polix install` installs what the agent needs, from the binary, so every release brings its plugin and hooks with
it. Running it again rewrites what changed and removes what the release dropped. Without `--agent` it sets up
Claude Code alone, even when Codex is on the `PATH` or configured: Codex is set up only with `--agent codex`, which
also prints that Codex support is not implemented in this release and the setup is untested. It has two parts:

- The plugin `polix`, for the user, since it helps in any repository. It is the folder `plugins/polix/` of this
  repository, embedded in the binary (package `plugins`): skills (`workflow` writes `polix.yaml`, `rule` audits and writes
  the folder of rules, `risk` calibrates `risk.weights` and the thresholds of the measures on the history of commits,
  `doctor` fixes the setup, `task` adds a task to the backlog `tasks/` below `path` from a template with a frontmatter, ready
  for `spec`, `think` thinks a doubt or a topic through with the user in free conversation, before any idea
  exists, changing nothing unless asked, `grill-me` interviews the user one decision at a time on what they want of a change, the what and
  the how only the user should decide, exploring the code itself, and returns a brief without editing anything, which
  feeds `spec` or the agent that edits the code directly in the flow without a plan; run on its own, once it writes
  the brief it asks the next step: write a plan, which it never starts but tells the user to run `spec` in
  the same session, implement the change in the session without a plan, or stop; polix enforces neither flow,
  each repository injects the one it wants from its `polix.yaml`, `spec` takes the brief from `grill-me`, which it
  invokes, and writes a plan in the folder of plans on a new branch named as the plan, driven by its outcome
  (`Overview`, then
  `Specification` with the outcome, its design and examples, the scope and the acceptance criteria, then `Approach`
  with the tasks, and the user approves its outcome before it is built; it creates the branch with `git switch -c`
  before writing the plan, asks the user when the branch already exists, and records it in `branch`; before the
  approval the read-only agent `critic` receives only the plan file, as the builder reads it, and reviews it for
  undefined facts, contradictions, edge cases left open, tasks an executor could not build without deciding and
  tasks over the size limit, reading it as any text, once; each task states its `expected_files`, the files it is expected
  to change with the callers that follow, and `spec` splits a task over 20 by behaviour, with a refactor first or
  by expand-contract, or records in `decisions` why it cannot; the skill fixes what the plan settles and asks the rest through `grill-me`, and `spec`
  never runs in plan mode), `build` implements an approved plan or a brief of `grill-me` in the session itself, then
  launches `reviewer` and `verifier` (only `reviewer` for a brief) once on the whole change, triages their findings
  with the user once and fixes those picked, and never commits; `build-with-agents` switches to the `branch` of an approved plan, which needs a clean working tree,
  and implements it unattended, one task at a time: a `builder` agent builds the task, retried once when it is not
  `done`, the agent `reviewer` (the code's quality) reviews that task once and its findings are only noted for the
  user, never sent back to the builder, and `build-with-agents` commits it as `T<N>: <title>` with the plan, unless git ignores
  the plan; a hook that rejects that commit gets one fix of the builder, without a review; a task still not `done`
  after its retry, or whose commit fails again, leaves the plan `blocked`, with its work uncommitted and no later
  task built, and `build-with-agents` resumes it once a person clears it. After the last task it has the `verifier` check the
  whole plan against it, the only check against the plan, since no verifier runs in a task, and the first that
  sets the acceptance criteria, which stay `pending` until then; it fixes what the verifier finds in up to three
  iterations, each round left open committed as
  `Final rev<R>: <title of the plan>`, whose fixes the `reviewer` also reviews, only noting its findings, commits
  them as `Final:`, and leaves the plan in `review`, never `done`: its report gives the `blocking` and `major`
  findings of the reviewer grouped by root cause and counts the `minor` ones, then asks the user, round after round,
  to fix all of them, fix the ones they name, as a new iteration of `final`, or close the plan, which it sets
  `done` and commits as `Close:`; run on a plan in `review`, it goes straight to that question. It
  never pushes nor updates the docs of the project, and reports the stats of the build, with the time and
  iterations of each task, `review` reviews the code of a change without a plan with the agent `reviewer` and saves
  the report
  in the folder of reports, `audit` audits the repository with several `auditor` agents in parallel and saves the
  report in the folder of reports, `architecture` measures the architecture of the repository, or of a part, in
  nine dimensions (cohesion, coupling, growth, replaceability, dependencies, conformance, testability, simplicity
  and agent-safety), each scored 1 to 5 by a rubric on the metrics of the graph of imports and of the history and on
  the code, alone in the session, critically: it names the weakness of each, challenges the declared architecture and
  lists the agent traps and the cases no module handles, each with the guard that would close it, and saves in the
  folder of reports one report with prioritized recommendations, two or three possible solutions for each high one,
  changing nothing else, `synthesize` condenses Markdown in place in caveman style, cutting filler, repetition and the information and steps the user approves,
  while keeping its format, its readability and every instruction and fact, `improving-agent-context` maps what an agent receives
  in each phase of the flow, from the repository and from outside it, and rewrites the repository, as the
  user confirms, so each fact is stated once, in its home and the same way in every phase, `writing-skills` and `writing-agents` write a skill or a
  subagent in one format,
  whose `Limits` hold only what applies across its steps) and, for Claude Code, agents (`builder`, which
  builds one task of a plan in the way that best fits its work, code, docs, configuration or data, in the method
  its project injects at its start, if any, or fixes the findings of its checks, without committing, and
  the read-only `critic`, which reviews a plan for internal coherence and wording before its approval, knowing
  nothing of the method of development, `verifier`, which
  checks a change against its plan, `reviewer`, which reviews the quality of the code by reading it, and
  `auditor`). Install writes it,
  with the version of the binary in its manifests, to the local marketplace
  `~/.polix/marketplace/` and registers it. A development build, whose version is always `dev`, writes
  `0.0.0-dev+<hash of the plugin>` instead, so every change of the plugin is a new version.
  - Claude Code: `claude plugin marketplace add ~/.polix/marketplace --scope user` and
    `claude plugin install polix@polix --scope user`. Claude Code copies the plugin to its cache
    (`~/.claude/plugins/cache/polix/polix/<version>`), so after rewriting the folder install and update run
    `claude plugin update`, which copies it only when its version changed; it loads in the next session. Its
    skills are `/polix:workflow`, `/polix:rule`, `/polix:risk`, `/polix:doctor`, `/polix:initialize`, `/polix:task`,
    `/polix:think`, `/polix:grill-me`, `/polix:spec`, `/polix:build`, `/polix:build-with-agents`, `/polix:review`, `/polix:audit`, `/polix:architecture`, `/polix:synthesize`, `/polix:improving-agent-context`, `/polix:writing-skills` and
    `/polix:writing-agents`, its agents `polix:builder`, `polix:verifier`, `polix:reviewer`, `polix:critic` and
    `polix:auditor`. The skills `spec`, `build`, `build-with-agents`, `review` and `audit` launch the agents; Codex, which has no agents of
    plugins and whose support is not
    implemented, would follow the file of the agent in the session instead.
  - Conventions, which the tests of the package `plugins` check. Every skill and every agent runs only when the user
    or the workflow of the project asks for it, as its description says, and the frontmatter enforces it; a skill
    the model cannot invoke says it runs only when the user asks for it. No skill declares `effort` nor `model`:
    Claude Code holds them only for the turn that invokes the skill and then resumes the ones of the session, so a
    skill runs on the effort and model of the session. The exception is `synthesize`, with `effort: high` and
    `model: opus`: only the user runs it and it rewrites the whole file in the turn that invokes it, unless it stops
    to ask before overwriting a file git cannot restore. The agents keep both in their frontmatter, as the default
    for a launch without them, since a subagent holds them for its whole context.
    Only `doctor`, `risk` and `workflow` set up polix and name it: the other skills and every agent work in any
    project, governed by polix or not. They take the folders of plans, rules, reports and tasks from `AGENTS.md`,
    `CLAUDE.md` or the session, where the start context of polix names them, `ai/` by default, and the base branch
    from `AGENTS.md`, `CLAUDE.md` or the default branch of `origin`, else `main`. They name each other without the
    prefix of the plugin, and the skills pass the folder of rules in their prompt (`Rules:`) to the agents that judge
    the code against it, `reviewer` and `auditor`; `critic` gets only the plan, and `builder` finds the
    folder as `AGENTS.md` or `CLAUDE.md` names it, else `ai/rules/`.
    `rule` audits the rules and asks about each finding alone, then checks what it writes by parsing it and running each new `check` as `AGENTS.md` runs the checks.
    `initialize`, `doctor`, `risk`, `review`, `audit` and `synthesize` carry `disable-model-invocation: true`: only
    the user runs them, typing the command; when a message of polix asks for one, as the session start does for
    `/polix:doctor`, the model tells the user to run it. `task`, `spec`, `build` and `build-with-agents` stay open
    to the model, so it invokes them itself when the workflow asks, as a gate without a plan does for `/polix:spec`.
    `workflow` and `rule`
    stay open to the model but carry `paths` (`polix.yaml`, `**/rules/*.yaml`): the model sees them only while it
    works on those files, whatever the `path` of the folder of rules.
    `writing-skills` and `writing-agents` stay open too, with `paths` on `**/skills/**` and `**/agents/*.md`, and so
    does `grill-me`, without `paths`, since `spec` invokes it. Every
    skill and agent names the invariants of its whole task `## Limits`, never `## Rules`, which in polix are the
    rules of the folder of rules. The agents stay
    open to the model, so a rule that asks for `polix:reviewer` still works.
    The read-only agents (`critic`, `verifier`, `reviewer`, `auditor`) fill the report template inside their own file. The skills `audit` and `review`
    save their report in the folder of reports from the `template.md` next to them; a `polix:reviewer` launched
    without a skill answers in the chat and saves no file. `spec` writes the plan as a Markdown file from the
    `spec.md` next to it, where each fact lives in one place and the others name it by its id (`LIT-NN`,
    `CUJ-NN`, `AC-NN`, `TN`); its YAML frontmatter is the contract `build-with-agents` reads and writes (`status`, `agents`,
    `stats` and the maps `tasks` and `acceptance` of the status of each task and criterion), while the agents read its
    body as prose and find each item by its id. `build-with-agents` writes each pass on a task or on the final verification in a
    file next to the plan from the `pass.md` next to it, `<plan>.t3.md` for the first pass of T3, `<plan>.t3.rev1.md`
    for its first iteration, `<plan>.final.md` and `<plan>.final.rev1.md` for the final verification, with the
    evidence of the builder, the findings and the evidence of the criteria; the plan never holds them. A task is one
    behaviour that its own checks show, with no size in lines, and its `tests` are optional: `[]` for a task no
    test can observe, such as one that changes only docs; `spec` imposes no method of testing, which the project
    injects. `build-with-agents` coordinates the run and is the only one that edits the plan and commits: for each task the
    builder builds it and reports its status and evidence, `build-with-agents` writes them in the file of its pass, with the builder's
    departures and, when the method of its project runs one, the failures of its baseline as lines `Departure:` and
    `Baseline:` of the evidence, which the checks and the builders of its later passes read, then the reviewer
    reviews that task, while the builder gets the task base, the commit the task started from, as `Base:`, and uses
    it as the base version of a differential check; the reviewer reviews the uncommitted change against `HEAD`,
    reading only the diff and running nothing but `git`: the whole task, or in a re-review of `final`, whose
    `Previous` names an iteration, only the lines that iteration changed, marking each new finding with its
    `Origin`, `fix` when `HEAD` does not have the problem and `earlier` when it does; its findings are noted in the
    file of the pass with the status `noted`, and no builder reads nor fixes them; the plan's `verification` is
    run by the builder alone, once per pass, and by the hooks of the project; when the verifier leaves something
    to fix, it adds an iteration (`<plan>.final.rev<R>.md`) with the findings to fix (`FND-NN`), commits the round,
    and launches the builder on it; a hook that rejects a round commit is a finding of that iteration, with the
    round left uncommitted; `final` stops after three iterations of the run, or two that fixed nothing; in every
    review a bug on an
    edge case is `major` only when the reviewer names a realistic input that reaches it, else `minor`; it sets in
    `stats` of the frontmatter of the plan its `start`, `end`, `duration`,
    the `iterations`, its runs, the `timeline`, the start, end and duration of each run on a task or on `final`, with
    the `files` and `lines` the whole task changed in the entry of its commit,
    written right before its commit, and the `code` it changed; it launches the builder, the verifier and the reviewer each with the `model`
    and `effort` of its item of `agents` of the plan, which `spec` proposes (builder and verifier `sonnet`, reviewer `opus`, all `medium`) and the user may change,
    `inherit` or a missing item leaving it to the frontmatter of the agent; a run that did not end resumes
    where its last iteration stopped, or at the first task without its commit.
  - Codex, only with `--agent codex` (not implemented): `codex plugin marketplace add ~/.polix/marketplace` and
    `[plugins."polix@polix"] enabled = true` in `~/.codex/config.toml`, the rest of the file kept. Codex documents
    no command to install a plugin without its interface, and this part was never checked against a running
    Codex. Codex plugins carry no agents.

  When the CLI of an agent is not on the `PATH`, install writes the plugin and prints the commands to run by hand.
- The hooks, for the repository of the working directory (or `--dir`), since they belong to the project like its
  `polix.yaml` and are committed with it: merged into `.claude/settings.json`, and into `.codex/hooks.json` only with
  `--agent codex`. For Claude Code they cover `SessionStart`, `UserPromptSubmit`, `SubagentStart` (the start of a
  subagent, `subagent_start`), `PreToolUse` (matcher `Edit|Write|MultiEdit|NotebookEdit|Bash|Skill`, where `Skill`
  gives the event `skill`), `PostToolUse`, `PostToolUseFailure` (a failed command reaches
  `post_command` with a non-zero `exit`; a failed edit runs no `post_edit`), `SubagentStop` and `Stop`; Codex gets
  the same events except `PostToolUseFailure`. Rerunning install adds `SubagentStart` to the hooks of an earlier
  release. Every handler
  of polix, the session start update included, carries `"statusMessage": "polix"`, so both agents show `polix` next
  to their spinner while the hook runs and the user knows who the wait is on; rerunning install adds it to the
  hooks of an earlier release. Every
  other setting, event and hook of those files is kept in its order, and the hooks of polix take the place of the
  ones they replace, so the file only changes where polix changed. A group that mixes a hook of polix with other
  commands keeps the other commands, and the hook of polix goes to a group of its own. Each group of hooks of an
  event, of polix or not, is written on one line, and the rest of the file is indented with two spaces. A
  symlinked file is written through the link, to its target, and an existing file keeps its permissions. Codex skips new or changed hooks until the
  user trusts them with `/hooks`. The plugin brings no hooks.

  With the hooks of Claude Code, install also turns its auto memory off in the same `.claude/settings.json`, in
  the same write: `"autoMemoryEnabled": false`. The auto memory lets the agent save notes in one session and load
  them in the next ones, outside the repository and outside polix, so they could steer a session away from the
  workflow and the rules polix enforces. Install writes `false` whatever value the key had, in its place when the
  file has it and as the last key otherwise, and a file that already holds it and the current hooks is not
  changed; there is no flag to keep the auto memory on. The summary to confirm names the file as `the hooks of
  <file>, with auto memory off`, and the report adds `Auto memory of Claude Code is off in <file>, so every session
  follows the rules of polix.` right after the hooks registered. Only the project settings get it, committed so the
  whole team does: never `.claude/settings.local.json`, the settings of the user nor `.codex/hooks.json`.
  `polix uninstall` removes the hooks and leaves the setting, since it cannot tell whether install or the team
  wrote it, so a file left with only that key stays.
- The hooks of git, for the same repository, whatever the agents and also without `githooks` in `polix.yaml`:
  `hook.polix-pre-commit` and `hook.polix-commit-msg` in its local git configuration, each with one `event` and the
  `command` `polix githook <event>`, in place of the values they had, every other key kept (see
  [The gates of git: githooks](#the-gates-of-git-githooks)). They live in `.git/config`, which is not committed:
  each clone runs `polix install` once, or a session of the AI does it when `polix.yaml` declares `githooks`. When git does not list them afterwards (`git hook list`, older than 2.54),
  install keeps them and warns that git does not run hooks from its configuration, so the githooks of `polix.yaml`
  do not apply until git is updated.

`polix install` writes three parts, each alone with its flag and all of them when none is given: the plugin of the
user (`--skills`), the hooks of the agents of the repository (`--hooks`) and its hooks of git (`--githooks`); the
flags combine, so `polix install --hooks --githooks` registers both kinds of hooks without touching the plugin.

Before writing, install asks to confirm a summary of what it writes: as the parts ask, the plugin and the hooks file
of each agent, the one of Claude Code with its auto memory off, and, in a repository, the hooks of git
`hook.polix-pre-commit` and `hook.polix-commit-msg` in its local git configuration. `polix uninstall` asks the same
for what it removes, without the auto memory, which it leaves.

`polix install --githooks` writes only the two hooks of git of the repository: no plugin, no hooks of the agents
and no marketplace. It never asks for confirmation (`--yes` and `--quiet` are accepted and change nothing) and
prints only the lines of what changed, nothing when the hooks are already there, so it can run on every session
start. When git does not list them afterwards it keeps them, prints the warning on stderr and exits with 1, unlike
`polix install` with other parts, which exits with 0. Alone with `--agent`, or outside a git repository, it is an
error that exits with 1 and writes nothing; so is `--hooks` outside a git repository.

`--skills` installs only the plugin; outside a git repository, without flags, that is all install does. `--user`,
hidden, is `--skills` as polix 0.6 and earlier named it. `polix doctor` checks Codex
only when polix is registered for it, so a Codex user who never passed `--agent codex` gets no Codex finding.
`polix uninstall` removes the same parts, with the same flags, and without `--agent` those of both agents, so it
also removes a Codex setup: with the plugin it unregisters it from each agent and, for both, removes
`~/.polix/marketplace/`; with the hooks it removes the hooks of polix of the repository, and a hooks file when
nothing else is left in it, leaving `"autoMemoryEnabled": false` and so the file that holds it; and with the hooks of git the two of its local git configuration, without flags only
for both agents, since install writes them for any agent.

The plugin only arrives with `polix install`: the repository serves no marketplace of its own. The
reference of the skill `workflow` (`plugins/polix/skills/workflow/reference.yaml`) is a copy of
`examples/polix.yaml`, kept equal by a test; `claude plugin validate plugins/polix` checks the plugin.

Claude Code merges the hooks of the project, local and user settings, so polix registered in two of them runs
twice, which doubles every block and every observed line: `polix install` warns about it and `polix doctor` fails until
one of them goes. `examples/claude-settings.json` and `examples/codex-hooks.json` are, byte for byte, what install
writes in an empty repository for each agent (a test keeps them equal; the Codex one only with `--agent codex`);
they remain for a rollout that renders the settings itself.

On `SessionStart` with matcher `startup` (a new session, not a resume, a clear or a compaction) the hooks
also run `polix update --hook`: it keeps polix up to date and then runs `polix doctor --hook`, which reports any
problem of the machine or the repository. Update and doctor are one command because Claude Code runs the hooks of
an event in parallel, and doctor must see the binary the update left. These commands are committed in the
repositories and must keep working with every later release, so what they do lives in the binary: an earlier
build registered `polix update --hook; polix doctor --hook`, which `polix install`, or a `polix update` run by a
person, replaces (the session start hook never touches the files of the repository); until then the doctor runs
twice at session start. The session start hook itself installs nothing: a `polix.yaml` that declares `githooks`
does, through the entry of `start` it expands into, which runs `polix install --githooks` (see
[The gates of git: githooks](#the-gates-of-git-githooks)).

Every hook command is a plain `polix ...` call, with no shell syntax, because Claude Code runs hook commands
with `sh -c` on macOS and Linux, with Git Bash on Windows, or with PowerShell on Windows when Git Bash is not
installed (Git for Windows is optional). A plain command means the same in all of them; `command -v`, `||` or
`{ ...; }` would break under PowerShell. For the same reason a hook cannot detect that polix is missing: until
it is installed, the hooks fail with "command not found" (or "is not recognized" in PowerShell), which Claude
Code treats as a non blocking error, and the workflow does not apply on that machine. The fragment of
`examples/AGENTS-polix.md` covers that case.

Every `run` of one hook call shares a budget of 10 minutes (commands and rule checks together), and the hooks
set the `timeout` of each `polix hook` to 900 seconds, above it. The default of Claude Code is 600
seconds (30 on `UserPromptSubmit`), not above the budget, so a long gate could be killed and the action let
through; `polix doctor` warns about it.
When the budget runs out, polix kills the command or the check and waits at most 5 seconds more for its output: a
grandchild that keeps the output open (a server started in the background) no longer holds the hook, although it
may outlive the budget, since polix does not kill the whole process tree.

## Known limits

- Codex is not implemented: an adapter (`polix hook codex`) and an opt-in install (`polix install --agent codex`)
  exist, but they were never tested against a running Codex. Its tool names (`shell`, `apply_patch`...), whether
  it has a subagent stop event and how its hooks set a timeout are still unknown.
- A `git commit` is recognised on the line parsed as bash: a command, nested ones included, that is `git commit`
  once its assignments, wrappers and global options of git are dropped; `echo "git commit"` no longer counts. A
  commit run through a variable, an alias or a script that is not literal (`$GIT commit`, `bash -c "$CMD"`) is not
  seen, nor one behind a wrapper polix does not know or a wrapper option that takes a value (`timeout 60 git
  commit`, `nice -n 10 git commit`, `sudo -u x git commit`), which the former regular expression caught; a line the parser rejects falls back to a regular expression, for which the text of a commit inside
  quotes counts too. The start context asks the agent to run `git commit` by its name, never through an alias, a
  variable, a script or a wrapper such as `timeout`, so it stays recognisable. A `git commit -a`, `-am`, `--all` or
  with paths after it stages files without a `git add`, so no entry on `git add*` (nor `format_on_save`) sees that
  staging: the start context asks the agent to stage with `git add` or `git stage`, and `check_on_save` still checks
  the commit.
  A commit in another repository skips the entries of `pre_commit` only in the plain forms of the allowlist (see
  [How a hook call is answered](#how-a-hook-call-is-answered)); `cd <folder> && git commit`, `git -C ~/x commit`,
  `git -c user.name=x -C ../x commit` or a line with any other command still counts as a commit of this repository
  and meets its gates. The other repository is trusted as it is: its own hooks, or a setup prepared to write into
  this one by other means than linking its objects or refs, are not inspected, like the rest of the protections a
  guard against mistakes rather than against an agent set on getting around them.
- The presets `forbid_commit_no_verify` and `forbid_git_destructive_commands` of `guardrails.builtin` are items of
  `forbidden_commands`, globs over the text of each command, so they see what `forbidden_commands` sees and no more.
  A form their patterns do not match passes: a group of short options with `-n` that is not the word `-n` alone
  (`git commit -nm x`), one that does not start with `-f` (`git clean -xfd`), an abbreviation of a long option git
  accepts (`git commit --no-veri`, `git push --forc`), git run by another name, case or path (`GIT push -f`,
  `/usr/bin/git push -f`, `git.exe push -f`), through an alias, a variable or a script that is not literal (`$GIT
  push -f`, `bash -c "$CMD"`), or behind a wrapper or a shell the parser does not read (`timeout 60 git push -f`, `cmd
  /c "git push -f"`). On the side of the guard, the text of the command counts whole, so a commit message that cites
  `--no-verify` or a word `-n` is refused, as is a later option of the same command that starts with `-f` (`git push
  origin main -fake`). They cover only the forms of their keys: other ways to skip the hooks of git, as `git -c
  core.hooksPath=... commit`, and the `--no-verify` of `git merge`, `git am` and `git push` are not refused, nor is a
  push refspec that starts with `+` (`git push origin +main`), which forces that branch. Like the rest of the
  protections, they guard against mistakes, not against an agent set on getting around them.
- `guardrails.builtin.check_polix_files`, on by default, gives every repository with a `polix.yaml` gates of git, so
  every session start runs `polix install --githooks`, which needs git 2.54 or later: on an older git the agent is
  told on every start that the hooks of git are not installed, until the repository sets `check_polix_files: false`.
- `post_commit` fires after a command line that ended with exit code 0 and holds a `git commit` that decides that
  code, so `git commit --dry-run` and a commit with nothing to commit that exits 0 fire it too. In Codex, whose
  response may give no exit code, a failed commit reads as 0 and fires it (Codex support is not implemented). A line
  with two commits measures only the last one, and `git commit --amend` measures the amended commit: the commit just
  made is the one HEAD points to when the event is evaluated, compared with its first parent.
- Every hook call reads the whole file of its session, which grows with the session: one decision per answer, and
  one line per event where something acted or was observed. The files of old sessions, and the old `log.jsonl`, stay on disk
  until removed by hand.
- The state lives in the session: a new session, rather than `claude --resume`, runs again the checks that passed
  and asks again for the reviews that finished, even on the same content.
- A subagent type launched twice in a session gets an `inject` that acts once again only because the first one
  finished; two of them running at once share it, so the second may not get it.
- A `run` whose result depends on more than the files (the network, the clock) is skipped after it passed once on
  a content: give it `always: true`.
- A scope too narrow lets a `finished` survive an edit it should have seen: `changed: "*.go"` ignores `go.mod`
  unless it is named too.
- Releases are not signed: `checksums.txt` protects against a corrupt or swapped download from a mirror, not
  against someone who can publish releases of the repository. Signing them (cosign, or GitHub artifact
  attestations) is pending.
- The actions of `.github/workflows/release.yml` are pinned by tag, not by commit SHA.
- The condition `pr` (state of the pull request) is not implemented.
- The file of a session is appended without a lock; parallel subagents of the session could in theory interleave
  lines.
- Injected rules are not bounded: a project with many rules without scope gets all of them on its first edit.
- The files a command changed are found by comparing two content hashes, which hold no file git ignores: a
  protected file that git ignores, as `.env`, is only guarded by the check of the command line before it runs, and a
  change to an ignored file is never evaluated as an edit.
- A protected file is put back as git would check it out from the snapshot, through its filters: with
  `core.autocrlf` or an `eol` attribute, a file the command found with other line endings comes back with those of
  git.
- What a command changed is judged with the `polix.yaml` read after it ran: a command that also leaves `polix.yaml`
  invalid, or takes a path out of `protected_files`, gets past the restore of that path. Protecting `polix.yaml`
  itself keeps the check of the command line before it runs, which catches the plain forms.
- A command that moves HEAD after writing, as `python3 x.py && git commit -am x`, is left alone as any change of git,
  so what it wrote is neither put back nor evaluated; `git stash apply` and `git cherry-pick -n`, also when it
  stops on its conflicts, move no ref polix sees, so what they bring is watched as if the agent wrote it.
- `refs/stash` is shared by every worktree of the repository: a `git stash` in another worktree while a command runs
  here leaves that command alone, so what it changed is neither put back nor evaluated.
- Commands running at once in the same session mix their changes: each one sees every change made while it ran, so
  an edit may be evaluated after the wrong command, or twice. A protected file is put back as the snapshot of the
  command that ends holds it: when one command changed it before another one started, the later one may put the
  changed content back. A person editing a protected file while a command of the agent runs may see it put back.
- Codex pairs a command with its snapshot by the command line, since polix knows no id of its tool calls: two
  identical command lines running at once share one snapshot.
- No tests inside `polix.yaml` yet, and expiring entries with `review_by` is pending.
- `finished` only says that a subagent ended on the content, not what it concluded: requiring the verdict of the
  reviewer needs its output in the input of the hook.
- `agents_are_running` in Codex counts by the log alone: Codex sends no list of work in flight, so a subagent whose
  end never reached polix counts as running until a new session, a resume or a clear. In Claude Code an interrupted
  subagent stays open until the next `stop` or `subagent_stop` that carries `background_tasks`, or a new session;
  a compaction keeps it open.
- Among the tasks of `background_tasks` only subagents count (shells, monitors and other tasks are left out), and
  their `status` is not read: every subagent listed counts as running. polix takes the `id` of a task for the
  `agent_id` of the subagent; this pairing is still to be checked against a running Claude Code, and a mismatch would
  end live subagents in the log and let the one that stops count itself.
- Lost lines of the log (parallel subagents appending at once) can leave a subagent open, holding back
  `check_on_stop` until the next reconciliation; `wait_agents: false` keeps an item running regardless.
- The hooks of git need git 2.54 or later: an older git ignores the keys of its configuration without error, so a
  team may believe its commits are gated; `polix install` and `polix doctor` warn about it.
- git runs the hooks of git with plain `polix`: a client without `polix` on its `PATH` (some GUI clients) aborts
  every commit with command not found until `polix` is on its `PATH`, or the commit is made with `--no-verify`.
- `core.commentChar auto` lets git pick a comment character polix cannot know: the first line of a message is then
  read with `#`.
- A `polix.yaml` that cannot be used aborts every commit of everyone until it is fixed; `--no-verify` skips it.
- Measured on macOS: about 13 ms per hook call without a workflow and about 130 ms for a stop that computes the
  content hash of a 730 file repository.
  Not measured on Windows yet.
