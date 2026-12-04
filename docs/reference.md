# polix.yaml reference

Every key, event, condition, verb and placeholder of `polix.yaml`, with its type, its default, what it does and
where it applies. For a whole workflow with every option in place see [`examples/polix.yaml`](../examples/polix.yaml);
for recipes by use case, [use-cases.md](use-cases.md); for the design behind it (protections, state, loop guard,
limits), [polix.md](polix.md).

Validate the file with `polix config check` and draw it with `polix graph`. `polix config check` rejects every
unknown key, event, condition or verb, so a typo never turns into an entry that silently stops applying.
`polix config fmt` formats it in place, keeping its comments (both take another workflow file as an argument, as
`polix config fmt examples/polix.yaml`): the keys of each section in the order of this
reference, with `requirements`, `guardrails`, `on` and `githooks` at the end; the items of a list and the keys you name (variables, globs of
`risk.weights` and `rules.run`) keep their order.

The file has two layers. [`guardrails`](#guardrails) holds the basics every project wants from the first minute,
each a short list. First the protections: files no agent writes, branches nobody commits on and commands no agent
runs. Then the lifecycle shortcuts, a command run at each moment of the work: the setup of every session start, the
formatter of each edited file, the formatter run before the agent stages files, the checks that must pass before
the agent ends its turn and the checks of every commit. [`on`](#on) is where the team orchestrates its flow (the
review subagents, the builder, the plan, the ticket), as entries per event. Files no agent writes and commands no
agent runs are protections of the engine, applied before every entry; the other seven shortcuts of `guardrails`
(`protected_branches`, `forbidden_skills` and the five lifecycle shortcuts) are only sugar: polix expands them into entries of `on`, or
of `githooks` for `check_on_save`, when it reads the file, and `polix graph` draws them, those of `githooks` in a
subgraph `githooks.<event>` after the events, with the name of their shortcut. Apart from both, [`githooks`](#githooks) holds the gates git itself runs on every commit, whoever
makes it, with a small vocabulary of its own.

- [The file at a glance](#the-file-at-a-glance)
- [Top-level keys](#top-level-keys)
- [Guardrails](#guardrails)
- [Entries](#entries)
- [Events](#events)
- [Conditions](#conditions)
- [Verbs](#verbs)
- [Githooks](#githooks-1)
- [Placeholders](#placeholders)
- [Path globs and command patterns](#path-globs-and-command-patterns)
- [How an event is evaluated](#how-an-event-is-evaluated)

## The file at a glance

```yaml
version: 1                       # required
path: ai                         # folder of the AI: rules/, plans/, reports/ and tasks/
requires: 0.3.0                  # oldest polix the file needs; the lifecycle shortcuts need a newer one
base_branch: [main, dev]         # branch the change merges into (polix rules check --run --changed)
stop_retries: 3                  # loop guard of stop and subagent_stop (default 1)
requirements: [go, golangci-lint]  # programs needed on the PATH, told to the AI on the first prompt
guardrails:                      # the basics every project wants
  builtin:                                      # the built-in good practices, each true when left out
    forbid_git_destructive_commands: false      # turn one off
  protected_files: [.env, /AGENTS.md]           # path globs no agent writes, before every entry
  protected_branches: [main, "release/*"]       # branches nobody commits on
  forbidden_commands:                           # commands no agent runs, before every entry
    - pattern: "git push --force*"
      reason: "No force pushes"
  forbidden_skills:                             # skills no one starts, blocked first on skill
    - pattern: "engineering:*"
      reason: "Use polix:review."
  exec_on_start:                                # runs on every session start
    - run: "uv sync --locked"
  format_on_edit:                               # runs after each edit of its path
    - run: "gofmt -w {path}"
      path: "*.go"
  format_on_save:                               # runs right before the agent stages files
    - run: "npx eslint --fix"
      changed: "*.ts"
  check_on_stop:                                # must pass before the agent ends its turn
    - run: "go test ./..."
      changed: "*.go"
      also_on_save: true                        # and on every commit, as an item of check_on_save
  check_on_save:                                # must pass on every commit, whoever makes it
    - run: "golangci-lint run ./..."
      changed: "*.go"
rules:
  run:                           # runner of each check, by glob
    "*_test.go": [go, test, "{dir}", -run, "^Test({names})$"]
risk:
  weights:                       # weight of each path in risk_score
    "*_test.go": 0.5
    "src/core/**": 3
vars:                            # variables from the branch name
  key:
    branch: "^([A-Z]+-[0-9]+)"
on:                              # the entries of each event
  pre_command:
    - when: { command: "terraform apply*" }
      unless: { branch: "^main$" }
      action:
        block: "terraform apply only runs from main"
  pre_commit:
    - when: { changed: "src/**" }
      unless: { finished: polix:reviewer }
      action:
        block: "Lanza polix:reviewer sobre el diff actual"
  post_commit:                   # after the agent's commit succeeded
    - when: { changed: "src/**" }
      action:
        inject: "Actualiza docs/ y comenta el commit {commit} en el ticket {key}"
githooks:                        # the gates git runs on every commit
  pre_commit:
    - when: { changed: "secrets/**" }
      action:
        block: "No se commitean secretos"
  commit_msg:
    - when: { branch: "^[A-Z]+-[0-9]+" }
      unless: { message: "^{key}: " }
      action:
        block: "El mensaje empieza por {key}: "
```

## Top-level keys

Every key but `version` is optional. The key `guardrails`, a map of shortcuts, has a section of its own after
this one: [Guardrails](#guardrails).

Earlier builds named three of them otherwise: `protected` is now [`guardrails.protected_files`](#protected_files),
`base` is now [`base_branch`](#base_branch), and the loop guard, `max_stop_blocks` and then `max_stop_retries`, is
now [`stop_retries`](#stop_retries).
The shortcut `run_on_stop` of `guardrails` is now [`check_on_stop`](#check_on_stop).
Only the new names are accepted: `polix config check` reports an old one with its line and its new spelling.

The keys `rules.path`, `plans`, `reports` and `guidance` are removed: the folders of the AI go below
[`path`](#path), and polix always injects the [start context](#start-context). `polix config check` reports each one
with its migration, and never as an option of a newer polix:

```text
polix.yaml:<line>: unknown key "plans": remove it: the plans go to plans/ below path (ai/plans by default)
polix.yaml:<line>: unknown key "reports": remove it: the reports go to reports/ below path (ai/reports by default)
polix.yaml:<line>: unknown key "guidance": remove it: polix always injects the rules on commits and the folders below path on start
unknown key "path" in rules (run): move it to the top-level key path, the folder that holds rules/ (ai by default)
```

### version

- Type: integer. Required.
- The version of the schema. The only one is `1`; any other value is a problem.

### path

- Type: a string. Default: `ai` (also when empty or only spaces).
- The folder of the AI, relative to the root: it holds `rules/`, `plans/`, `reports/` and `tasks/`. polix reads
  only `<path>/rules`, its `*.yaml`, and names the four folders to the agent in the
  [start context](#start-context); it moves or creates no folder.
- Cleaned: backslashes become `/`, the spaces around it, a leading `./` and a trailing `/` are dropped.
- `polix config check` rejects an absolute path or a drive of Windows, the root itself (`.`), a path out of the root
  (`..`) and a glob (`*`, `?`, `[`, `{`), as `path "../x" must be below the root`. A value that is not a string
  stops the parse.
- An older polix reports `path` as an unknown key: set [`requires`](#requires) to a release that knows it.

```yaml
version: 1
path: docs/ai      # the rules in docs/ai/rules/, the plans in docs/ai/plans/...
```

### requires

- Type: a version, as `0.2.0`. Default: none.
- The oldest polix that knows every option the file uses. It is read before the rest of the file: an older polix
  blocks edits and commands asking to run `polix update`, instead of reporting the new options as mistakes, and
  not even the main session may edit `polix.yaml` meanwhile. A development build ignores it.
- `polix config check` rejects a value that is not a version.
- A file that uses `exec_on_start`, `format_on_save`, `check_on_stop` or `check_on_save` of `guardrails` needs the
  release that brings the lifecycle shortcuts, the first after 0.9.0, and 0.3.0 is not enough: set `requires` to the
  release you install, so an older polix asks to update instead of reporting them as unknown keys.

### base_branch

- Type: a branch name, or a list of them. Default: `main`.
- The branch the change merges into. Only `polix rules check --run --changed` (CI) uses it: each candidate is tried
  locally and as `origin/<branch>`, and the one whose merge base is closest to HEAD wins. The hooks never use it:
  `changed` always compares with HEAD.
- `polix config check` rejects an empty name, and warns when no candidate exists.

```yaml
base_branch: main
base_branch: [main, dev]
```

### stop_retries

- Type: non-negative integer. Default: `1` (`0` also means 1).
- The loop guard: after this many blocks of the same entry of `stop` or `subagent_stop`, in the same session, by the
  same actor and on the same content, the agent may stop and the log records a `loop_guard` decision. A block let
  through does not end the evaluation, and a subagent let through does not count as `finished`. A `run` whose
  command writes files the tree does not ignore, the blocking one or an earlier one of the stop, does not escape it:
  while the agent changes nothing, the guard chains the blocks through the content each stop started from (see
  [polix.md](polix.md#loop-guard)).
- `polix config check` rejects a negative value (`stop_retries must be positive, got -1`), and reports the old names
  `max_stop_retries` and `max_stop_blocks` with the hint `use stop_retries`.

### rules

The rules on how to write the code, which polix injects and checks. Their folder is `rules/` below
[`path`](#path), `ai/rules` by default: polix reads its `*.yaml`, not its subfolders. The only key
of `rules` is `run`.

- `run`: a map of glob to argv: how the `check` of a rule runs, from the root and without a shell. The glob is
  matched against the path of the check (without `/`, against its base name); the first one that matches wins, in
  the order of the file. A check no glob matches runs as a program (its shebang; on Windows a `.sh` with the bash
  of Git for Windows and a `.py` with `py -3`, `python3` or `python`). There are no default runners.

Placeholders of the argv, only valid in `rules.run`:

- `{file}`: the check, relative to the root, with `/`.
- `{dir}`: its folder as `./<folder>` (`./` at the root).
- `{id}`: the id of the rule, `GOARCH-4`.
- `{name}`: the id with only letters and digits, `GOARCH4`.
- `{names}`: the names of the group joined with `|`, a regex alternation.
- `{files}`, `{dirs}`: one argument per distinct file or folder of the group; each must be a whole argument.

The checks whose argv, with the singular placeholders expanded, is the same share one invocation. When it fails,
each rule runs again alone to tell which ones fail.

```yaml
rules:
  run:
    "tests/architecture/*_test.go": [go, test, "{dir}", -run, "^Test({names})$"]   # one run per folder
    "*_test.go": [go, test, "{dir}", -run, "^Test{name}$"]                          # one run per rule
    "*.py": [uv, run, python, "{file}"]
```

`polix config check` reports an empty argv, an empty glob, an unknown placeholder and `{files}` or `{dirs}` inside
a longer argument.

### risk

- `weights`: an ordered map of path glob to a non-negative number, the weight of the matching files in
  [`risk_score`](#changed_lines-changed_files-risk_score). The first glob that matches a file wins; a file no glob
  matches weighs 1; `0` leaves it out. List the tests of a critical folder before the folder to make them weigh
  less.
- The score of a set of files is the sum of `weight × log2(1 + added + deleted lines)` of each, rounded.
- Calibrate it with `polix risk`, also on a past commit: `polix risk --commit <rev> --changed 'src/**'`.
- `polix config check` reports an empty glob or a negative weight; a weight that is not a number, or a key of `risk`
  other than `weights`, stops the parse.

```yaml
risk:
  weights:
    "*_test.go": 0.5
    "src/core/**": 3
    "docs/**": 0.2
    "*.lock": 0
```

### Start context

Not a key: the built-in text polix injects on every `start` (startup, resume, clear, compaction) of a valid file,
to Claude Code and Codex, in English, before the injects of the `start` entries. It asks for cooperation and blocks
nothing, and `subagent_start` gets none of it. Its text is the template `templates/session_start.md.tmpl` of the
binary: the rules on staging and commits, which allow every form polix recognises and name only what it misses, the
root of the working tree (with `/` on every system) and the four folders below [`path`](#path), each with its
purpose. With `path: docs/ai`:

```text
This project is managed by polix.
Follow these rules:
- Stage files with git add <paths> or git stage: never git commit -a, -am, --all or paths after git commit.
- Run git commit by its name: never through a git alias, a variable, a script or a wrapper such as timeout.
- End the line with the git commit, or follow it only with &&: after ; or | polix cannot tell whether it succeeded.
- Pass the commit message with -m, -F or a heredoc inside -m, so git never opens an editor.
- Otherwise polix misses the staging or the commit and skips its gates.
- The root of the project is /work/repo.
- Use these folders, below the root, and no other paths:
  - docs/ai/rules/: the rules on how to write the code, one yaml file per topic.
  - docs/ai/plans/: the implementation plans, one per file.
  - docs/ai/reports/: the reports of audits and reviews, one per file.
  - docs/ai/tasks/: the backlog of tasks, one per file.
```

It no longer asks to change files only with the edit tool: a repository that wants it writes an `inject` on `start`.

### vars

- Type: a map of name to a map of `branch: <regex>`. Default: none.
- Each variable is extracted from the current branch name with a Go (RE2) regular expression: its value is the
  first group, or the whole match without groups. When the regex does not match, the variable has no value: the
  condition [`var`](#var) fails and `{name}` is left as is.
- A variable cannot take the name of a built-in placeholder (`path`, `command`, `branch`, `changed_lines`,
  `changed_files`, `risk_score`, `commit`, `subject`), nor `message` once [`githooks`](#githooks) has an entry, and `branch` is its only
  key.

```yaml
vars:
  key:   # PLAT-123-add-retry -> PLAT-123
    branch: "^([A-Z][A-Z0-9]+-[0-9]+)"
  release:      # release/2.4 -> release/2.4
    branch: "^release/[0-9.]+$"
```

### requirements

- Type: a list of program names, or a map with `programs` and `variables`. Default: none.
- The programs the repository needs on the PATH, such as the linter, the test runner or the formatter its workflow
  runs. polix checks only these, plus `git`, which polix itself runs and adds to a non-empty list that does not name
  it, so the OK line of `polix doctor` counts it (a missing git is the `fail` of the area `git`, never a
  requirement): it never derives them from the commands of the workflow nor checks versions.
- On the first `prompt` of a session, before the entries, the hook looks them up and, when some are missing, tells
  the AI as a context: `These programs that polix.yaml requires are not on the PATH: <names>. Before doing anything
  else, tell the user which ones are missing and propose the commands that would install them; install nothing
  without the user's approval.` It is a once-only context: the later prompts
  of the session do not repeat it; it is due again after a `start` of the session (startup, resume, clear,
  compaction) and when the set of missing programs changes; a refused prompt does not count it as told. `start`
  never tells it, and it never blocks.
- `polix doctor` warns once per missing program, in the area `requirements`: `<program> is not on the PATH:
  polix.yaml requires it`; with every program found it gives one OK line, `<n> programs of requirements on the
  PATH`. A missing program never makes it fail; `polix doctor --hook` lists the missing ones.
- The lookup is that of the command of a `run`: the PATH the hooks give polix, not that of an interactive shell. On
  Windows it tries the extensions of `PATHEXT`, so write names without extension (`golangci-lint`, never
  `golangci-lint.exe`, which is missing on macOS and Linux). A shell alias or function, a script without extension
  that only Git Bash runs, and a program found only in the current folder count as missing.
- `polix config check` reports a single name, a key of the map that is not a list and an item that is not a name at their line, with the form
  the key takes (`requirements takes a list of programs, as [go, golangci-lint], or a map with programs and variables, as
  {programs: [go], variables: [GITHUB_TOKEN]}`), an empty name
  (`requirements: a program name cannot be empty`), a name with spaces around it, a path (`bin/tool`, which the
  lookup would resolve against the working folder instead of the PATH) and a repeated name.
- `polix config fmt` places it right before `guardrails`, keeping the order of its programs. A polix older than the
  key reports it as unknown: set `requires` to a release that knows it.
- Map form: `programs`, the list above, and `variables`, the environment variables the sessions need set, such as
  a token; both optional, and the list is the short form of `programs`. A variable is missing when it is undefined or
  empty; polix never reads its value beyond that, nor logs nor shows it. With only `variables`, no program is looked
  up, not even `git`.
- On the first `prompt`, missing variables add to the same once-only context the sentence `These environment
  variables that polix.yaml requires are not set: <names>.`, after that of the programs, and the context then ends
  with `Before doing anything else, tell the user which ones are missing and propose how to install or set them;
  install or set nothing without the user's approval.` With only programs missing, the context is the one above.
- `polix doctor` warns once per variable not set, after the lines of the programs and in file order:
  `<VAR> is not set: polix.yaml requires it`; with every variable set it gives one OK line, `<n> environment
  variables of requirements are set`.
- A variable is looked up in the environment polix runs with, with the case rules of the system: Windows finds a
  variable whatever the case of its name, while Linux and macOS do not, so write the names as the system sets them.
- `polix config check` reports, for `variables`, an empty name (`requirements: an environment variable name cannot
  be empty`), a name that is not a POSIX name (`requirements: "<name>" is not a valid environment variable name`) and
  a name repeated within its list; a name in both lists is no repetition. A key of the map other than `programs` and
  `variables` is `requirements: unknown key "<key>": use programs or variables`.
- `polix config fmt` writes the map with `programs` before `variables` and never turns one form into the other. A
  polix older than 0.20.0 rejects the map form: set `requires: 0.20.0` with it.

```yaml
requirements: [go, golangci-lint]
```

```yaml
# The map form, with requires: 0.20.0.
requirements:
  programs: [go, golangci-lint]
  variables: [GITHUB_TOKEN]
```

### on

A map of [event](#events) to a list of [entries](#entries).

### githooks

A map of the events of git, `pre_commit` and `commit_msg`, to a list of entries with the vocabulary of
[Githooks](#githooks-1). git runs them on every commit through the hooks `polix install` declares in the local git
configuration (git 2.54 or later); the events of the AI never evaluate them. `polix install --githooks` writes only
those two hooks, without asking, and exits with 1 when git does not run them; a hook disabled with
`hook.<name>.enabled=false` stays disabled, with a warning and exit 0.

Declaring githooks is enough: with at least one entry, or an item of [`check_on_save`](#check_on_save), the file
expands into one more entry first in `start`, from `githooks`, that runs `polix install --githooks` with
`always: true` and the message `The hooks of git of githooks are not installed, so the gates of githooks do not apply
to the commits:`, so every session start of the AI puts the hooks of git back. It takes the line of the first event
of `githooks` with entries, or of the first item of `check_on_save` when the file has no `githooks`. `polix graph`
draws it as `from githooks`, `polix config fmt` never writes it, and removing the entries of `githooks` and the items
of `check_on_save` turns it off.

## Guardrails

`guardrails` holds the built-in good practices and eight shortcuts, each with exactly one form, so every file reads
the same. They come in three groups, which `polix config fmt` writes in this order.

What polix applies by itself, unless the repository turns it off:

- [`builtin`](#builtin): a map of four switches, `true` or `false`, each `true` when left out.

The protections, what no actor may do:

- [`protected_files`](#protected_files): a list of path globs, each a string or a map with `path` (a glob or a list of globs) and `reason`;
- [`protected_branches`](#protected_branches): a list of branch names;
- [`forbidden_commands`](#forbidden_commands): a list of maps with `pattern` and `reason`;
- [`forbidden_skills`](#forbidden_skills): a list of maps with `pattern` and `reason`.

The lifecycle shortcuts, each a command run at one moment of the work, in the order the work reaches them. The verb
says what the command does, `exec_` prepares, `format_` changes files and `check_` gates; the suffix says when:

- [`exec_on_start`](#exec_on_start): a list of maps with `run` and `message`, run on every session start;
- [`format_on_edit`](#format_on_edit): a list of maps with `run`, `path` and `message`, run after each edit;
- [`format_on_save`](#format_on_save): a list of maps with `run`, `changed` and `message`, run right before the
  agent stages files;
- [`check_on_stop`](#check_on_stop): a list of maps with `run`, `changed`, `message`, `wait_agents` and
  `also_on_save`, run before the agent ends its turn, and on every commit too with `also_on_save`;
- [`check_on_save`](#check_on_save): a list of maps with `run`, `changed` and `message`, run by git on every
  commit, whoever makes it.

```yaml
guardrails:
  builtin: { check_polix_files: false }
  protected_files: [".env", ".env.*", "AGENTS.md"]
  protected_branches: [main, "release/*"]
  forbidden_commands:
    - pattern: "rm -rf /*"
    - pattern: "git push --force*"
      reason: "No force pushes: open a pull request"
  exec_on_start:
    - run: "uv sync --locked --quiet"
  format_on_edit:
    - run: "gofmt -w {path}"
      path: "*.go"
  format_on_save:
    - run: "npx eslint --fix"
      changed: "*.ts"
  check_on_stop:
    - run: "golangci-lint run ./..."
      changed: "*.go"
    - run: "go test ./..."
      changed: ["*.go", go.mod, go.sum]
  check_on_save:
    - run: "go test ./..."
      changed: ["*.go", go.mod, go.sum]
```

`protected_files` and `forbidden_commands` are protections of the engine: with a valid file, the hook applies them
right after the protection of the state of polix, before every entry of `on`, to every actor, the main session
included, without exceptions. `protected_files` is also a shortcut: each item expands into one `block` entry of
`pre_edit`, first among the entries of `pre_edit`, and `polix graph` draws it as any entry, `from
guardrails.protected_files`. A denial is logged as `guardrails.protected_files` or `guardrails.forbidden_commands`, or
from `guardrails.builtin.<key>` for an item a preset of `builtin` adds, and `polix graph` draws the written
`forbidden_commands` in a subgraph `guardrails` before the events.

`protected_branches`, `forbidden_skills` and the lifecycle shortcuts are only sugar: when polix reads the file it
expands each one into ordinary entries of `on`, or of `githooks` for `check_on_save`, and from then on the hook,
`polix graph`, the repeat rules and the loop guard see only entries. Each expanded entry takes the line of the item it
comes from and the path of its shortcut as its origin (`guardrails.format_on_edit`), which `polix graph` labels `from
guardrails.<shortcut>`. When a shortcut falls short, write the entries it expands into in `on` or `githooks` and tune
them.

`polix config check` reports, each at the line of its item:

- a value in another form than the one of its shortcut, with that form: a single string for `protected_files` or
  `protected_branches`, or a string where a list of maps or a map goes in the others;
- an unknown key inside `guardrails`, with the list of its keys, and an unknown key of an item, with its keys;
  `run_on_stop`, the old name of `check_on_stop`, with the hint `use check_on_stop`;
- a `pattern` of `forbidden_skills` that starts with `/`;
- an empty glob, pattern or branch name, an item without `path`, `pattern` or `run`, a `path`, `pattern`, `reason`
  or `message` that is not a text, a `run` that is not a command, and the problems of the entry an item expands into (an
  unknown placeholder in `run`, say).

### builtin

- Type: a map of `true` or `false` with the keys `forbid_commit_no_verify`, `forbid_git_destructive_commands`,
  `format_polix_files` and `check_polix_files`, in that order. Default: each key `true` when left out, as the
  whole map, also without `guardrails`.
- `forbid_commit_no_verify`: refuses an agent's `git commit` that skips the hooks of git, in every repository, with
  the items of `forbidden_commands` `git commit*--no-verify*`, `git commit* -n *` and `git commit* -n`, so `-n`
  counts as a word of its own (`-nm` does not). Reason: `Never skip the git hooks: fix what they block and commit
  again.`
- `forbid_git_destructive_commands`: refuses an agent's forced `git push`, `git reset --hard` and forced `git clean`
  with the items `git push*--force*` (`--force-with-lease` included), `git push* -f*`, `git reset*--hard*`, `git
  clean* -f*` and `git clean*--force*`. Reasons: `Never force a push: ask the user to run it if it is needed.`, `git
  reset --hard discards changes for good: ask the user to run it.` and `git clean -f deletes untracked files for
  good: ask the user to run it.` A push refspec that starts with `+` and `git clean -xfd` are not refused.
- `format_polix_files`: two entries first on `post_edit`, before those of `format_on_edit`, that run `polix config
  fmt` when the edited path is `/polix.yaml` and `polix rules fmt` when it is `<path>/rules/*.yaml`
  (`ai/rules/*.yaml` by default), without message.
- `check_polix_files`: the first entry of `githooks.pre_commit`, that runs `polix config check` when a staged file
  is `/polix.yaml` (the rules are validated by `polix rules check`, not on commit); as any entry of `githooks`, it
  makes every session start install the hooks of git, which needs git 2.54 or later.
- The two blocks are presets: at load they expand into their items of `forbidden_commands`, before the written
  ones, at the line of `builtin`, so with a valid file they apply to every actor as any item does, matched against
  the text of each command of the line, nested ones the shell parser reads included; a commit message that cites
  `--no-verify` or a word `-n` is refused too. Each refusal is its reason followed by the line, logged from
  `guardrails.builtin.<key>`; `polix graph` draws each item first in the subgraph `guardrails` with its pattern, its
  reason and `from guardrails.builtin.<key>`, and the entries of the other two `from guardrails.builtin.<key>`.
- `polix config check` reports a value other than `true` or `false` (`guardrails.builtin: format_polix_files must
  be true or false`, the practice staying on) and an unknown key (`unknown key "bogus" in guardrails.builtin
  (forbid_commit_no_verify, forbid_git_destructive_commands, format_polix_files, check_polix_files)`) at the line of
  the key, and a value that is not a map as `guardrails.builtin takes a map of true or false, as {
  forbid_git_destructive_commands: false }`. A polix older than `builtin` reports it as an unknown key of
  `guardrails`, so a file that writes it sets `requires`.

```yaml
guardrails:
  builtin:
    forbid_git_destructive_commands: false   # this repository forces its pushes on purpose
    check_polix_files: false                 # git is older than 2.54 here
```

### protected_files

- Type: a list of path globs, each a string (`- AGENTS.md`) or a map of `path` and an optional `reason`
  (`- { path: "internal/platform/**", reason: "Ask your human." }`). The `path` of a map may also be a list of
  globs that share its `reason` (`- { path: ["/polix.yaml", "ai/rules/**"], reason: "Ask your human." }`); an
  empty list is an error. An empty `reason` is none. A polix older than it rejects a map item, or a list in its
  `path`, so a file that uses one sets `requires` to a release that knows it.
- Paths no actor writes, the main session included. It expands into one `block` entry of `pre_edit` per item, first
  among those of `pre_edit`, with the message `{path} is protected in polix.yaml: <reason>`. An edit of a matching path is denied, and so is a command that
  writes files and names one (the heuristic of [`writes`](#writes)), on `pre_command` and `pre_commit`. Reading is
  allowed. It also covers the files git ignores, such as `.env`, but never an edit outside the repository.
- A glob without `/` matches the name in any folder (`.env`); a leading `/` anchors it to the root
  (`/AGENTS.md`); `**` covers a folder (`ai/rules/**`). On macOS and Windows it ignores case.
- Built in, even without this key: nobody writes the state of polix (`<git-dir>/polix/`).
- Messages: `<path> is protected in polix.yaml: only a person changes it.`, and, for a command on a folder or a
  wildcard that holds a protected path, `<folder> holds <glob>, protected in polix.yaml: only a person changes it.`
  (`ai holds ai/rules/**, ...` for `rm -rf ai`). The `reason` of the first matching item, in file order, replaces
  `only a person changes it.`. After a command changed a protected file and polix put it back, the refusal is
  that message followed by `A command changed <path> and polix put it back.`, as for any `block` of `pre_edit`.
- No exceptions: to let an actor or a branch through, take the glob out and write a `block` in `on` with `path`,
  `writes` and an `unless`; the entry also fires on the files git ignores, unless its `unless` leaves them out with `path`.

```yaml
guardrails:
  protected_files: [".env", "AGENTS.md"]
```

### protected_branches

- Type: a list of branch names. A `*` in a name matches any text, slashes included (`release/*`).
- Branches nobody commits on.
- Expansion: one regular entry on `pre_commit` with [`branch`](#branch), an anchored regular expression of the
  names, whose message asks to create a branch for the change.

```yaml
guardrails:
  protected_branches: [main, "release/*"]
# expands into
on:
  pre_commit:
    - when: { branch: "^(?:main|release/.*)$" }
      action:
        block: "{branch} is protected in polix.yaml: create a branch for this change and commit there."
```

### forbidden_commands

- Type: a list of maps, each with:
  - `pattern`: required, a [command pattern](#command-patterns);
  - `reason`: optional, the message for the AI.
- Commands no actor runs, the main session included, in any position of the line: the line is parsed as bash into
  its commands, nested ones included, and each is matched whole, as written or normalized, as for the condition
  [`command`](#command): `rm -rf*` also denies `sudo rm -rf /`, `env X=1 rm -rf /` and `bash -c 'rm -rf /'`.
- A guard aimed at accidents, not at an agent set on getting around it. A pattern misses another spelling of the
  same command (`rm -fr /`, `git push -f`, the flags in another order), a wrapper it does not know or one with an
  option that takes a value (`timeout 10 rm -rf /`, `sudo -u root rm -rf /`), a script that is not literal
  (`bash -c "$CMD"`) and a command run through another interpreter (`python -c '...'`). List the usual spellings:
  `rm -rf /*`, `git push*--force*`, `git push* -f*`.
- On `pre_command` and `pre_commit`, the first item in the order of the file whose pattern matches a command of the
  line denies it, with its `reason` or, without one, `This command is forbidden by polix.yaml: a person must run
  it.`, followed by the line of the command. The log records the line of the item.
- No exceptions: a command forbidden only for some actors or on some branches is a `block` in `on` with
  [`command`](#command) and those conditions.

```yaml
guardrails:
  forbidden_commands:
    - pattern: "rm -rf /*"
    - pattern: "git push --force*"
      reason: "No force pushes: open a pull request"
```

### forbidden_skills

- Type: a list of maps, each with:
  - `pattern`: required, a [skill glob](#skill-globs), without the `/` that types the skill;
  - `reason`: optional, the message of the block; `{skill}` and the other placeholders of `skill` expand in it.
- Skills no one starts, typed by the person or called by the agent, whatever the actor: a typed skill is refused
  with its prompt. Without `reason` the message is `The skill {skill} is forbidden by polix.yaml.`
- A typed skill comes as typed: `/code-review` comes as `code-review`, even when it is the skill of a plugin, so
  `engineering:*` does not refuse it. Forbid that name too, or write `*code-review` for both.
- Expands into one entry per item, first on the event `skill`, before the entries written there and in the order of
  the file: a `block` with `when: { skill: <pattern> }`, from `guardrails.forbidden_skills` at the line of the item.
- polix only sees a skill that starts through the tool `Skill` or a typed prompt: Codex has no event `skill`, so it
  never blocks there, and a subagent that imitates a skill without starting it goes through.
- A polix older than the shortcut reports `forbidden_skills` as an unknown key of `guardrails`: a file that writes
  it sets `requires` to the release that ships it.

```yaml
guardrails:
  forbidden_skills:
    - pattern: "engineering:*"
      reason: "Use polix:review."
    - pattern: simplify          # the generic skill, not polix:simplify
```

expands into

```yaml
on:
  skill:
    - when: { skill: "engineering:*" }
      action: { block: "Use polix:review." }
    - when: { skill: simplify }
      action: { block: "The skill {skill} is forbidden by polix.yaml." }
```

### exec_on_start

- Type: a list of maps, each with:
  - `run`: required, a command as the verb [`run`](#run) takes it, a string split on spaces or a list of arguments;
  - `message`: optional, the text before the output of a failure.
- The commands that prepare the environment on every start of a session (startup, resume, clear and compaction),
  such as the dependencies of the tests. A failure never blocks the start: its message and output reach the AI as
  context.
- Expansion: one regular entry on `start` per item, without `when`, with `run` and `always: true`, so it runs on
  every start, also on a content it passed on. Its entries come after the entry that installs the hooks of git
  (see [Githooks](#githooks)) and before the entries of `start` written in `on`. A step that should run once per
  content is an entry of `on.start` without `always`.

```yaml
guardrails:
  exec_on_start:
    - run: "uv sync --locked --quiet"
      message: "uv could not install the test dependencies:"
# expands into
on:
  start:
    - action:
        run:
          command: "uv sync --locked --quiet"
          message: "uv could not install the test dependencies:"
          always: true
```

### format_on_edit

- Type: a list of maps, each with:
  - `run`: required, a command as the verb [`run`](#run) takes it, a string split on spaces or a list of
    arguments, placeholders allowed (`{path}` is the edited file);
  - `path`: optional, a path glob or a list of them, matched against the edited file;
  - `message`: optional, the text before the output of a failure.
- The command that formats or lints each edited file. Without `path` it runs on every edited file. A failure never
  blocks, since the edit already happened: its output reaches the AI as context.
- The filter is `path`, the edited file, not `changed`, which holds for any file not committed yet and would format
  a file of another kind.
- Expansion: one regular entry on `post_edit` per item, with `run`, and with the condition `path` when it has one.

```yaml
guardrails:
  format_on_edit:
    - run: "gofmt -w {path}"
      path: "*.go"
    - run: "npx eslint {path}"
      path: ["*.ts", "*.tsx"]
      message: "eslint:"
# expands into
on:
  post_edit:
    - when: { path: "*.go" }
      action:
        run: "gofmt -w {path}"
    - when: { path: ["*.ts", "*.tsx"] }
      action:
        run:
          command: "npx eslint {path}"
          message: "eslint:"
```

### format_on_save

- Type: a list of maps, each with:
  - `run`: required, a command, as in `exec_on_start`;
  - `changed`: optional, a path glob or a list of them: the item runs only when a file not committed yet matches
    (the condition [`changed`](#changed)); without it, on every line that stages files;
  - `message`: optional, the text before the output of a failure.
- The commands that format or fix the files right before the agent stages them: on a command line of the agent with
  `git add` or `git stage`, also one where a `git commit` follows them. A failure blocks the line, its message first,
  and a run that passed is not run again in the session on the same content.
- `git commit -a`, `-am`, `--all` and paths after `git commit` stage without `git add`, so no item runs on them;
  [`check_on_save`](#check_on_save) still checks such a commit. A command line of a person is never seen.
- Expansion: one regular entry on `pre_command` per item, with `run`, the condition
  `command: ["git add*", "git stage*"]` and, when it has one, `changed`.

```yaml
guardrails:
  format_on_save:
    - run: "npx eslint --fix"
      changed: "*.ts"
      message: "ESLint left problems:"
# expands into
on:
  pre_command:
    - when: { command: ["git add*", "git stage*"], changed: "*.ts" }
      action:
        run:
          command: "npx eslint --fix"
          message: "ESLint left problems:"
```

### check_on_stop

- Type: a list of maps, each with:
  - `run`: required, a command, as in `format_on_edit`;
  - `changed`: optional, a path glob or a list of them: the check runs only when a file not committed yet matches
    (the condition [`changed`](#changed), which also sets the [scope](#scope-of-an-entry) of the entry);
  - `message`: optional, the text before the output of a failure;
  - `wait_agents`: optional, `true` or `false`, `true` when left out: the check waits for the subagents of the
    session still running (the condition [`agents_are_running`](#agents_are_running));
  - `also_on_save`: optional, `true` or `false`, `false` when left out: the check also runs on every commit, as an
    item of [`check_on_save`](#check_on_save) with its `run`, `changed` and `message`.
- The checks that must pass before the agent ends its turn. A failure blocks the `stop` with its output, up to the
  loop guard, and the first one that fails ends the evaluation, so list the cheaper or more basic check first. A
  check that passed is not run again in the session on the same content (see the repeat of [`run`](#run)).
- Expansion: one regular entry on `stop` per item, with `run`, and with the condition `changed` when it has one.
  An item that waits also gets `agents_are_running: false`: while a subagent of the session runs, its check is
  skipped, and it runs on the next `stop` after the subagents end. When at least one item waits, one more entry
  goes last on `stop`, after the entries written in `on`: a `notify` with `always`, under
  `agents_are_running: true` and a `changed` with the globs of every item that waits (none when one of them has
  none), with the text
  `check_on_stop waits for the subagents still running: its checks run on the next stop after they end.`
  `wait_agents: false` expands as before.
  With `also_on_save: true` the item also expands into one entry of `githooks.pre_commit`, after those of
  `check_on_save` and before those written there, with its `run`, `changed` and `message`, from
  `guardrails.check_on_stop` at the line of the item; `wait_agents` applies only to its entry on `stop`. Its strings
  are then also checked with the vocabulary of githooks: a placeholder git can never give is the problem
  `guardrails.check_on_stop: unknown placeholder {path} (githooks allow {branch}, or a variable of vars)`, never
  with the hint of a newer polix, and a value other than `true` or `false` is the problem
  `guardrails.check_on_stop: also_on_save must be true or false`, both at the line of the item.
  For `always`, the end of a subagent or a condition such as `finished`, write the entry in `on`.
- Its old name, `run_on_stop`, is rejected with the hint `use check_on_stop`.

```yaml
guardrails:
  check_on_stop:
    - run: "go test ./..."
      changed: ["*.go", go.mod, go.sum]
      message: "The tests fail:"
# expands into
on:
  stop:
    - when: { changed: ["*.go", go.mod, go.sum], agents_are_running: false }
      action:
        run:
          command: "go test ./..."
          message: "The tests fail:"
    # ... the entries written in on ...
    - when: { changed: ["*.go", go.mod, go.sum], agents_are_running: true }
      action:
        notify:
          message: "check_on_stop waits for the subagents still running: its checks run on the next stop after they end."
          always: true
```

### check_on_save

- Type: a list of maps, each with:
  - `run`: required, a command, as in `exec_on_start`;
  - `changed`: optional, a path glob or a list of them: the check runs only when a file staged for the commit
    matches (the condition `changed` of [githooks](#githooks-1)); without it, on every commit;
  - `message`: optional, the text before the line of a failure.
- The checks git runs on every commit, whoever makes it: a person, an IDE or an agent. A failure aborts the commit
  with the message and the line `<command> failed: <error>`, each line prefixed `polix: `, and the first failure ends
  the evaluation. It needs the hooks of git (git 2.54 or later), and `git commit --no-verify` skips it.
- It takes the vocabulary of [githooks](#githooks-1): its strings take only `{branch}` and the variables of `vars`, and
  it has no `wait_agents`, since git does not know the subagents of a session. Its problems start with
  `guardrails.check_on_save` at the line of the item:
  `guardrails.check_on_save: unknown placeholder {path} (githooks allow {branch}, or a variable of vars)`. A
  placeholder git can never give its hooks, `{path}` and `{command}` of an event of an agent or `{commit}` and
  `{subject}` of a commit already made, and `wait_agents` are names polix knows, so their problem never suggests a
  newer polix; a measure git can compute, such as `{changed_lines}`, may still come from a newer polix, so its
  problem does.
- Expansion: one entry of `githooks.pre_commit` per item, with `run` and, when it has one, `changed`, before the
  entries written in `githooks.pre_commit`. Like an entry of `githooks`, an item makes every session start install
  the hooks of git.

```yaml
guardrails:
  check_on_save:
    - run: "golangci-lint run ./..."
      changed: ["*.go", go.mod, go.sum]
      message: "Fix the lint before committing:"
# expands into
githooks:
  pre_commit:
    - when: { changed: ["*.go", go.mod, go.sum] }
      action:
        run:
          command: "golangci-lint run ./..."
          message: "Fix the lint before committing:"
    # ... the entries written in githooks.pre_commit ...
```

### Order of the expanded entries

In each event the entries come in this order, each group in the order of the file:

1. the entries of `forbidden_skills`, `builtin.format_polix_files`, `protected_branches`, `exec_on_start`,
   `format_on_edit`, `format_on_save` and `check_on_stop`;
2. the entries written in `on`;
3. the `notify` of the items of `check_on_stop` that wait, when there is one.

On `start`, the entry that installs the hooks of git comes before all of them. On `githooks.pre_commit`, the entry of
`builtin.check_polix_files`, then those of `check_on_save`, then those of the items of `check_on_stop` with
`also_on_save` come before those written there.

So the basics run before the flow of the team, and `protected_files` and `forbidden_commands`, the items of the
presets of `builtin` included, which are no entries, before both; the entries of `protected_files` are the first of
`pre_edit`.

## Entries

```yaml
- when: { <condition>: <value>, ... }    # optional: all must hold
  unless: { <condition>: <value>, ... }  # optional: skip the entry when all hold
  action:                                # required: exactly one verb
    <verb>: <value>
```

- `when`: a map of [conditions](#conditions), all of which must hold. Without it the entry always applies.
- `unless`: a map of conditions; the entry is skipped when all of them hold. Without it nothing skips the entry.
- `action`: a map with exactly one [verb](#verbs): `block`, `run`, `inject`, `notify` or `warn`.

An exception to an entry is a `not` in its `when`, or a condition in its `unless`. A YAML comment above the entry
is the place for its reason, for people; the message of a `block` or a `run` is the reason the AI reads, and the
message of a `notify` is what the user reads.

Two orders of the entries of an event are problems. An entry after a `block` without `when`, `unless` or `once`
never runs (outside `stop` and `subagent_stop`, whose loop guard lets the later entries run). A `notify` followed in
its event by an entry that may block it, a `block` or a `run` on an event where a run blocks, would be swallowed
whenever that entry blocks, since a blocked event shows the user no message: put the notice after the gate, or into
its message. Both problems name the lines of the two entries.

The entries skip the edits outside the repository, but not those of files git ignores: a plan, a build output or a
local `.env` fires the entries that hold for it, `format_on_edit` among them. To leave such files out of an entry,
write a `not` with [`path`](#path) in its `when`. The protection of the state of polix,
[`protected_files`](#protected_files) and [`forbidden_commands`](#forbidden_commands) reach an ignored file too.

## Events

In lifecycle order. Valid verbs and specific conditions per event. The verbs of each event are only those Claude
Code and Codex both support on it, so the file means the same in each agent: `polix config check` reports any other
verb at the line of its entry, naming the event, the verb, why and the verbs the event allows.

### start

- When: a session starts, resumes, is cleared or is compacted.
- Verbs: `inject`, `run`, `notify`, `warn`. It cannot be blocked: a failing `run` reaches the AI as context.
- Every `inject` acts every time on `start`, so the context survives a compaction; `always` has no effect. A
  `notify` already shown in the session is not shown again after a compaction.
- The [start context](#start-context) always comes first, before the contexts of the entries.

### prompt

- When: the user sends a prompt.
- Verbs: `block`, `run`, `inject`, `notify`, `warn`. A block rejects the prompt before the model sees it; an inject adds
  context to it. An inject before a block that rejects the prompt is not counted as given.

### subagent_start

- When: a subagent starts, with a new context, before its first tool use; `actor` is its type.
- Verbs: `inject`, `run`, `notify`, `warn`. It cannot be blocked: a failing `run` reaches the subagent as context.
- Every `inject` acts every time on `subagent_start`, as on `start`; `always` has no effect. It gets neither the
  start context nor the context of `requirements`, which go to the main session.
- When the workflow has an `inject` that acts once, it makes those injects due again for that subagent type only:
  the main session and the other types keep theirs.

### pre_edit

- When: before the agent edits a file, once per path.
- Verbs: `block`, `run`, `inject`, `notify`, `warn`. A block denies the edit.
- Conditions of its own: [`path`](#path).

### post_edit

- When: after the agent edited a file, once per path.
- Verbs: `run`, `inject`, `notify`, `warn`. It cannot be blocked: a failing `run` reaches the AI as context (feedback, not a
  gate).
- Conditions of its own: [`path`](#path).

### pre_command

- When: before a shell command runs.
- Verbs: `block`, `run`, `inject`, `notify`, `warn`. A block denies the command.
- Conditions of its own: [`command`](#command), [`writes`](#writes).

### post_command

- When: after a shell command ran, or failed to run.
- Verbs: `run`, `inject`, `notify`, `warn`. It cannot be blocked: a failing `run` reaches the AI as context.
- Conditions of its own: [`command`](#command), [`writes`](#writes), [`exit`](#exit).

### pre_commit

- When: before a command line that holds a `git commit` runs, right after its `pre_command`.
- Verbs: `block`, `run`, `inject`, `notify`, `warn`. A block denies the commit.
- Conditions of its own: [`command`](#command), [`writes`](#writes).

### post_commit

- When: after a command line that holds a `git commit` ended with exit code 0 and a `git commit` of it decides that
  code (alone, last, or followed by `&&`), right after its `post_command`. A failed line, a commit that does not
  decide the exit code (`git commit -m x; echo done`) and a line whose commits all happen in another repository
  (`git -C ../other commit`) give none. It is polix's event: no new hook is installed. It covers the commits of the
  agent, not those a person makes.
- Verbs: `run`, `inject`, `notify`, `warn`. It cannot be blocked, since the commit already happened: `block` is rejected, and
  a failing `run` reaches the AI as context.
- Every `inject` and `notify` acts every time on `post_commit`, so the reminder follows each commit; `always` has no
  effect and polix writes no `injected` or `notified` line for them.
- Conditions of its own: [`command`](#command), [`writes`](#writes). [`exit`](#exit) is rejected: it would always
  be `0`.
- [`changed`](#changed), the measures and their placeholders look at the commit just made (the one HEAD points to,
  against its first parent, or the empty tree for a root commit), not at the working tree. If polix cannot read it,
  `changed` and the measures hold, the measure placeholders expand to `?` and the call warns.
- [`run`](#run) with `rules: changed` checks the rules of the files of the commit just made; if polix cannot read
  it, the run fails, so the AI learns it, instead of passing with no checks. Its repeat is keyed by the commit
  (`rules changed@<short hash>`), so a pass on the commit never spares the same run on `stop` or `post_command`,
  which check the files not committed yet, nor theirs it.
- Placeholders of its own: [`{commit}` and `{subject}`](#placeholders).
- Needs a polix that knows the event: an older one reports `post_commit` as unknown, so set
  [`requires`](#requires) to a release that has it.

### subagent_stop

- When: a subagent is about to end; `actor` is its type.
- Verbs: `block`, `run`, `notify`. A block keeps the subagent working, up to the loop guard. `inject` and `warn` are rejected:
  an agent that stops cannot receive context.

### stop

- When: the main session is about to end its turn; `actor` is always `session`. A subagent ends with
  `subagent_stop`, which never runs these entries.
- Verbs: `block`, `run`, `notify`. A block keeps the session working, up to the loop guard. `inject` and `warn` are
  rejected.

## Conditions

Each condition goes in a `when`, an `unless`, a `not` or an `any`. Those that take a list accept a single string
as a list of one. Placeholders are expanded in every string value except `branch`.

### branch

- Value: a regular expression (Go RE2).
- Holds when the current branch matches it. It is not anchored: write `^main$` for a whole match. On a detached
  HEAD the branch is empty. Placeholders are not expanded.
- Events: all.

```yaml
when: { branch: "^(main|dev)$" }
```

### var

- Value: a variable name of [`vars`](#vars), or a list of them.
- Holds when every variable of the list has a value, that is, its regex matched the branch.
- Events: all. `polix config check` rejects a variable not defined in `vars`.

```yaml
unless: { var: key }
when: { var: [key, release] }
```

### path

- Value: a path glob, or a list of them.
- Holds when the edited path matches any of them, whether git tracks the file or ignores it. On macOS and Windows, whose file names ignore case, it ignores
  case too, so `.ENV` matches `.env` there.
- Events: `pre_edit`, `post_edit` only.

```yaml
when: { path: ["*.ts", "*.tsx"] }
when: { not: { path: "ai/plans/{key}-*.md" } }
```

### changed

- Value: a path glob, or a list of them.
- Holds when some file not committed yet (it differs from HEAD, or it is untracked and not ignored) matches any of
  them. Once committed a file no longer counts: the change is reviewed commit by commit. On `post_commit` it is the
  other way round: the files of the commit just made count, and the working tree does not.
- It also sets the scope of the entry: the files the measures, `finished` and a `once` block look at (see
  [Scope](#scope-of-an-entry)).
- Events: all.

```yaml
when: { changed: ["*.go", go.mod, go.sum] }
```

### file

- Value: a path glob, or a list of them.
- Holds when some file of the working tree matches any of them, whether git tracks it, leaves it untracked or
  ignores it. That includes the files under `.git`, and those of nested repositories. With
  [`contains`](#contains), some matching file must also hold the text.
- A glob with a folder (`ai/plans/*.md`) only looks inside that folder, and a glob without one (`*.js`, `polix.yaml`)
  looks at the whole tree, `node_modules` and `.git` included, which costs time on a large tree: give the glob a
  folder when you can. A folder that does not exist holds for no file, with no error. Symbolic links count as the
  files they are and are never followed, and a folder that cannot be read is skipped.
- [`changed`](#changed) and the measures keep leaving out the files git ignores.
- Events: all.

```yaml
unless: { file: "ai/plans/{key}-*.md" }
```

### contains

- Value: a text (placeholders allowed).
- Only next to `file`: some file that matches `file`, ignored ones included, holds this text, as a plain substring.
- Never directly inside `any`, where it would hold on its own; inside a `not` within an `any` it is valid.

```yaml
unless: { file: CHANGELOG.md, contains: "{key}" }
```

### command

- Value: a command pattern, or a list of them.
- Holds when some command of the line matches any pattern. The line is parsed as bash into its commands
  (`cd x && just test 2>&1 | tail -3` gives `cd x`, `just test 2>&1` and `tail -3`), nested ones included
  (`bash -c '...'`, `$(...)`, subshells, `if`, `for`, `eval`), and each is matched whole, as written or normalized.
  See [command patterns](#command-patterns).
- Events: `pre_command`, `post_command`, `pre_commit`, `post_commit`.

```yaml
when: { command: ["git push*origin main*", "git push --force*"] }
```

### writes

- Value: a path glob, or a list of them.
- Holds when some command of the line writes a matching path: the target of a redirection into the repository
  (`>`, `>>`, `&>`...; not `2>&1`, `/dev/null` or a path outside), or a file named by a program that writes by
  itself (`rm`, `mv`, `cp`, `tee`, `touch`, `ln`, `chmod`, `install`, `rsync`, `truncate`, `dd of=`, `sed -i`,
  `perl -i`), which also counts on a folder that holds the path or a wildcard that reaches it (`rm -rf ai/*` for
  `ai/rules/**`). Reading never counts.
- A guard aimed at accidents: it sees the commands nested in literal `bash -c` scripts and substitutions, but not
  writes through another interpreter (`python -c`), a script that is not literal, a path reached through `cd`, or
  `find -delete`. On macOS and Windows it ignores case.
- Events: `pre_command`, `post_command`, `pre_commit`, `post_commit`.

```yaml
when: { writes: ["polix.yaml", "ai/rules/**"], not: { actor: session } }
```

### exit

- Value: an integer.
- Holds when the exit code of the command line equals it. A command that failed to run without an exit code counts
  as `1`. Next to `command`, it only holds when a matching command decides the code of the line: alone, last, or
  followed by `&&` (in `just test | tail`, `tail` decides it).
- Events: `post_command` only.

```yaml
when: { command: "just test*", exit: 1 }
when: { command: "npm install*", exit: 0 }
```

### actor

- Value: `session` (the main session) or a subagent type, or a list of them.
- Holds when who acts is any of them. An agent of a plugin is named with its prefix (`polix:reviewer`,
  `acme:builder`); an agent of `.claude/agents/` by its bare name. On `stop` the actor is always `session`; on
  `subagent_start` it is the type of the subagent that starts, and on `subagent_stop` the type of the subagent that
  ends.
- Events: all.

```yaml
unless: { actor: [acme:builder, acme:builder-ui] }
```

### skill

- Value: a [skill glob](#skill-globs), or a list of them.
- Holds when any of them matches the full name of the skill that starts: as it came, with the prefix of its plugin
  (`polix:spec`); a typed skill comes as typed, so `/spec` comes as `spec`. A blank name never holds.
- Events: `skill`.

```yaml
when: { skill: "polix:spec" }
when: { skill: ["*:code-review", code-review] }
```

### started

- Value: a [skill glob](#skill-globs), or a list of them.
- Holds when a skill whose full name matches any of them started earlier in this session, on any event, branch and
  HEAD, so a commit never resets it. The start of the current event does not count for itself, and a start a block
  refused never counts. Codex has no event `skill`, so it never holds there.
- Events: all.

```yaml
when: { not: { started: "polix:build" } }
```

### finished

- Value: a subagent type, or a list of them.
- Holds when every subagent of the list ended in this session, on this branch or on another one with the same HEAD
  commit (a branch made with `git checkout -b` after the review), its `subagent_stop` was not refused nor let
  through by the loop guard, and the files of the [scope](#scope-of-an-entry) of the entry did not change since.
  polix observes the end of those subagents by itself: no entry on `subagent_stop` is needed. It never holds without
  a known content hash, so a broken git asks again. A new session asks again, even on the same content;
  `claude --resume` keeps the session, and what ended in it. An empty list, or a type whose placeholders expand to
  nothing, never holds.
- Events: all.

```yaml
unless: { finished: polix:reviewer }
unless: { finished: [polix:reviewer, acme:security-reviewer] }
```

### finished_since_commit

- Value: a subagent type, or a list of them.
- Holds when the latest end in this session of every subagent of the list, with a hash and on any branch, was on the
  commit HEAD points to now, its `subagent_stop` neither refused nor let through by the loop guard. It ignores the
  [scope](#scope-of-an-entry) and never compares the content, so an edit after the subagent ended keeps it holding.
  A commit, or any other move of HEAD to another commit, stops it holding until the type ends again; a move back to
  the recorded commit makes it hold again, unless the type ended on another commit in between. It never holds without a known HEAD,
  nor with an empty list or a type whose placeholders expand to nothing. polix observes the end of those
  subagents by itself. Use `finished` for a gate that must see the content.
- Events: all.

```yaml
unless: { finished_since_commit: polix:builder }
unless: { finished_since_commit: [polix:builder, polix:verifier] }
```

### agents_are_running

- Value: `true` or `false`.
- Holds when whether subagents of the session, of any type, are still running equals the value. The subagent that
  acts never counts itself, so on `subagent_stop` the last subagent to stop sees `false`. polix counts them from the
  starts and ends of subagents in its log; on a `stop` or `subagent_stop` of Claude Code it reads the list of work in
  flight the agent sends (`background_tasks`) and closes in the log the subagents missing from it, so an interrupted
  subagent stops counting. A new session, a resume or a clear closes every open subagent; a compaction does not.
  Codex counts by the log alone. A log that cannot be read counts as no subagent running.
- Events: all.

```yaml
when: { actor: session, agents_are_running: true }
unless: { agents_are_running: true }
```

### changed_lines, changed_files, risk_score

- Value: a non-negative integer. Each holds from that number up.
- They measure the change not committed yet (untracked files whole; on `post_commit`, the commit just made), over the
  files of the nearest `changed` (in their own map, else in the enclosing one), else the whole change:
  - `changed_lines`: added plus deleted lines;
  - `changed_files`: changed files, deleted and binary included;
  - `risk_score`: the score of [`risk.weights`](#risk).
- When git cannot measure the change they hold, and the call warns (fail closed). The measures are those of the
  start of the call.
- Events: all.

```yaml
when: { changed: "src/**", any: { changed_lines: 150, changed_files: 5, risk_score: 25 } }
```

### not

- Value: a map of conditions.
- Holds unless every nested condition holds: with one nested condition it is its negation; with several, it fails
  only when all of them hold.

```yaml
when: { not: { actor: session, path: "docs/**" } }  # every edit but those of the main session in docs/
```

### any

- Value: a non-empty map of conditions.
- Holds when at least one nested condition holds. It may hold a `not`, and sit inside one. A `changed` inside it
  scopes the measures inside it.

```yaml
when: { command: "git push*", any: { branch: "^(main|dev)$", not: { finished: polix:reviewer } } }
```

### Scope of an entry

The scope of an entry is the set of files the nearest `changed` of its `when` names, or the whole tree without
one. The measures, `finished` and a `once` block look only at those files: a review of `changed: "src/**"` survives
an edit of `README.md`, and any edit of `src/` asks for a new one. Name in `changed` every file the subagent reviews:
`go.mod` is not `*.go`.

## Verbs

The `action` of an entry holds exactly one verb. Each has a short form, its value alone, and a long form, a map.

### block

Blocks the event with a message for the AI.

- Events: `prompt`, `pre_edit`, `pre_command`, `pre_commit`, `subagent_stop`, `stop`.
- Short form: the message (placeholders allowed).
- Long form:
  - `message`: required, the message;
  - `once`: boolean, default `false`.
- Repeat: a gate blocks every time its entry applies, until its `unless` holds. With `once: true` it is a reminder:
  it blocks the first attempt of an actor in a session on a content (of its scope) and lets the next one through;
  another actor, a new session or an edit inside the scope is reminded again. A rule that must hold has no `once`.

```yaml
action:
  block: "No hay ticket: crea la rama con /ticket"
action:
  block:
    once: true
    message: "Revisa si README.md y docs/ deben cambiar; si no, repite el commit."
```

### run

Runs a command from the root without a shell (no pipes, redirections or globs), or the checks of the rules.

- Events: all. On `prompt`, `pre_edit`, `pre_command`, `pre_commit`, `subagent_stop` and `stop` a failure blocks,
  as a `block` does; on `start`, `subagent_start`, `post_edit`, `post_command` and `post_commit` it reaches the AI as
  context.
- Short form: the command, a string split on spaces or a list of arguments (placeholders allowed in each; `{path}`
  stays one argument).
- Long form, exactly one of:
  - `command`: the same command;
  - `rules`: `changed` (the checks of the rules whose scope matches the changed files; on `post_commit`, the files
    of the commit just made, and a commit polix cannot read fails the run with `The commit cannot be read:
    <error>`) or a path such as `"{path}"`;
  plus:
  - `message`: the text before the output of a failure (placeholders allowed);
  - `always`: boolean, default `false`.
- A failure answers with the message, a blank line, `<command> failed: <error>` and the last 15 lines of the
  output, indented (the failing rule ids and their output for `rules`); a longer output adds `(last 15 of <n>
  lines)` to that line.
- Repeat: a run that passed is not run again in this session on the same content, on the same branch or on another
  one with the same HEAD commit, keyed by what it runs (so two entries
  that run `just test` share it, and `{path}` makes one key per path); a failing run runs again on the next event.
  A new session runs it again, even on the same content; `claude --resume` keeps the session, and what passed in it.
  `always: true` runs it every time, for a result that depends on more than the files (network, clock).
- Every run of one hook call shares a budget of 10 minutes.

```yaml
action:
  run: "uv run ruff check {path}"
action:
  run: [npx, prettier, --write, "{path}"]
action:
  run:
    command: just test
    message: "Los tests no pasan sobre este diff:"
action:
  run:
    rules: changed
```

### inject

Injects a text for the AI, as context.

- Events: all but `subagent_stop` and `stop`.
- Short form: the text (placeholders allowed).
- Long form, exactly one of:
  - `text`: a literal text (placeholders allowed);
  - `file`: a file of the repository (placeholders allowed); a missing file injects nothing;
  - `rules`: a path such as `"{path}"`: the rules whose scope matches it, each as `- <id>: <description>`;
  plus:
  - `always`: boolean, default `false`.
- Repeat: each actor gets each expanded text once per session, and again after a compaction or, for a subagent, on
  its next run (its `subagent_start` or the end of the previous one); an `inject` of `rules` gives each rule once per
  actor and session. A placeholder that changes on every event (`{command}`, a measure) makes a new text each time.
  `always: true` injects it on every event. On `start`, `subagent_start` and `post_commit` every inject acts every
  time.

```yaml
action:
  inject: "Rama {branch}: el flujo es ticket, plan, build, review y commit."
action:
  inject:
    file: docs/flujo.md
action:
  inject:
    rules: "{path}"
action:
  inject:
    always: true
    text: "Los tests fallan: arréglalos antes de seguir."
```

### notify

Shows a message to the user, never to the AI: the agent shows it as `polix: <message>` (the `systemMessage` of the
answer of the hook), and it spends none of the context of the AI.

- Events: all, after the entries of the event that may block it: a `block`, or a `run` on `prompt`, `pre_edit`,
  `pre_command`, `pre_commit`, `subagent_stop` or `stop`. A blocked event shows the user no message, so
  `polix config check` rejects a `notify` before such an entry, naming both lines: put it after the gate, or put the
  text into the message of the block.
- Short form: the message (placeholders allowed).
- Long form:
  - `message`: required, the message;
  - `always`: boolean, default `false`.
- A message that expands to nothing shows nothing.
- Repeat: each entry shows each expanded text once per session, whatever the actor: a subagent, a compaction or the
  end of a subagent never show it again. A placeholder that changes the text makes a new notice. `always: true`
  shows it every time its entry applies, and on `post_commit` every notice shows every time, with no line written.
  Each notice shown is a `notify` decision in the log, listed by `polix log`;
  one that does not show is a `skip` decision.

```yaml
action:
  notify: "Rama de release {release}: avisa a QA antes de publicar."
action:
  notify:
    always: true
    message: "Estás en {branch}."
```

### warn

Tells the AI something without blocking the event, and shows the same text to the user: the text is added unchanged
to the context of the AI (the `additionalContext` of the answer of the hook), and the agent shows it to the user as
`polix: <message>` (the `systemMessage`).

- Events: all but `stop` and `subagent_stop`, where the agent cannot receive context; never in `githooks`.
- Short form only: the message (placeholders allowed). A map is an error of the loading, `warn takes a message`.
- A message that expands to nothing warns nothing and is not logged.
- Repeat: every time its entry applies, with no state in the log; there is no `once` nor `always`. Each warning is a
  `warn` decision in the log, listed by `polix log`.
- With an entry after it that blocks the event, the warning follows the reasons of the block; when the block
  refuses a prompt, on `prompt` or on the `skill` it types, the prompt never reaches the AI, so no warning of the
  call is logged. After an entry that blocks, it never runs, as
  any entry.

```yaml
action:
  warn: "Editas {path}: revisa docs/polix.md."
```

## Githooks

The entries of `githooks` keep the shape of an [entry](#entries) (`when`, `unless`, `action`), in file order, and
the first one that blocks ends the evaluation and aborts the commit. Their vocabulary is their own; anything else
is a problem of `polix config check` at the line of its entry. The items of
[`guardrails.check_on_save`](#check_on_save) are entries of `pre_commit` too, before those written there, with the
same vocabulary.

```yaml
githooks:
  pre_commit:                      # before the commit is made
    - when: { branch: "^main$", changed: "*.go" }
      action:
        block: "No se commitea Go en main"

    - action:
        run:
          command: go vet ./...
          message: "Arregla go vet"
  commit_msg:                      # once the message is written
    - unless: { message: ["^(feat|fix|docs|chore): ", "^Merge "] }
      action:
        block: "Usa un prefijo convencional: {message}"
```

Events:

- `pre_commit`: git runs `polix githook pre-commit` before the commit is made.
- `commit_msg`: git runs `polix githook commit-msg <file>` once the message is written, with the file of the
  message.

Verbs:

- `block`: a message, or a map of `message`; it aborts the commit with the message. `once` is rejected: githooks
  keep no log.
- `run`: a command (a string split on spaces, or a list of arguments, never run through a shell), or
  a map of `command` and `message`. It runs from the root on every commit, without a time limit, with its output
  live in the terminal; when it fails the commit is aborted with its `message` and `<command> failed: <error>`.
  `rules` and `always` are rejected.
- `inject` and `notify` are rejected: they have nobody to reach.

Conditions, each a string or a list that holds when one item matches; a negation goes in `unless`, and `any`, `not`
and every other condition are rejected:

- `branch`: a regular expression of the current branch, not anchored, as the [`branch`](#branch) of `on`;
  placeholders are not expanded.
- `changed`: a path glob, or a list of them, of which one matches a file staged for the commit (the index against
  HEAD, deleted files included). A file modified and not staged does not count.
- `message`, only in `commit_msg`: a regular expression (Go RE2), or a list of them, of which one matches the first
  line of the message, never its body. The line is taken as git commits it: without the lines that start with the
  comment character of git (`#`, `core.commentChar` or `core.commentString`), without everything from the scissors
  line on, and without the blank lines before it.

Placeholders: `{branch}`, `{message}` (only in `commit_msg`) and the variables of [`vars`](#vars), in the messages
and the command of the verbs and in the patterns of `changed` and `message`. Any other placeholder is a problem.
In the regular expressions of `message` the value of a placeholder is matched literally: on branch `feat/a.b`,
`^{branch}: ` matches `feat/a.b: ` and not `feat/aXb: `.

Without `polix.yaml` or without entries for the event the commit goes on; a `polix.yaml` that cannot be used aborts
every commit with its problems. `git commit --no-verify` skips the hooks. The details are in
[polix.md](polix.md#the-gates-of-git-githooks).

## Placeholders

Expanded in the strings of conditions (except `branch`), verbs and `contains`. An unknown one is a problem, and so is
one written on an event that never gives it. A value the agent does not give (`{session}`, `{actor}`, `{agent}`,
`{abs_path}`, `{exit_code}`) expands to an empty text, never to `0`. The new ones need `requires` set to the first
release after 0.14.0.

- `{path}`: the edited path, relative to the root; only on `pre_edit` and `post_edit`.
- `{command}`: the whole command line; only on `pre_command`, `post_command`, `pre_commit` and `post_commit`.
- `{commit}`, `{subject}`: the short hash and the subject of the commit just made, as `git log -1 --format=%h` and
  `--format=%s` print them; only on `post_commit`, empty when polix cannot read the commit.
- `{root}`: the absolute path of the repository root, in the native form of the system; on every event.
- `{abs_path}`: the edited path as an absolute path, native; on `pre_edit` and `post_edit`.
- `{agent}`, `{session}`, `{actor}`, `{event}`: the agent (`claude` or `codex`), the session id it gives, the actor
  (the main session or the type of the subagent) and the neutral name of the event; on every event of the agent.
- `{exit_code}`: the exit code of the command, a decimal integer; on `post_command` and `post_commit`.
- `{branch}`: the current branch.
- `{changed_lines}`, `{changed_files}`, `{risk_score}`: the measures of the change not committed yet (on
  `post_commit`, of the commit just made), over the `changed` of the `when` of the entry, else the whole change; `?`
  when git cannot measure it.
- `{<var>}`: each variable of `vars`; left as is when it has no value.
- `{message}`: the first line of the message of the commit; only in the entries of `githooks.commit_msg`, which
  take `{branch}`, `{message}` and the variables, and no other (see [Githooks](#githooks-1)).

The placeholders of `rules.run` (`{file}`, `{dir}`, `{id}`, `{name}`, `{names}`, `{files}`, `{dirs}`) only exist
there.

## Path globs and command patterns

### Path globs

Used by `path`, `changed`, `file`, `writes`, `guardrails.protected_files`, the `path` of `format_on_edit`, the
`changed` of `format_on_save`, `check_on_stop` and `check_on_save`, `risk.weights` and the scopes of the rules.

- Relative to the root, with `/`; the whole path must match.
- `*` and `?` stay inside a segment; `**` crosses segments.
- A pattern without `/` also matches the base name in any folder: `*.md` matches `docs/guide.md`.
- A leading `/` anchors it to the root, as in `.gitignore`: `/polix.yaml` is not `examples/polix.yaml`.

### Command patterns

Used by `command` and the `pattern` of `forbidden_commands`. Each command of the line is matched whole, with its
surrounding spaces trimmed:

- `*` matches any text, spaces, slashes and line breaks included; `?` matches one character, a line break too. So
  `git commit*Co-Authored-By: Claude*` reaches a line of a message written in quotes or in a here-document.
- `just test` only matches the bare command; `just test*` also matches `just test -k x` or `just test 2>&1`.
- A pattern holds on the command as written or on its normalized form: without leading assignments, the wrappers
  `sudo`, `env`, `command`, `nohup`, `time`, `exec`, `xargs` and `nice` with their options, and the global options
  of git. `git add*` matches `git -C x add .` and `sudo env FOO=1 git add .`, but not `git commit -m "add foo"`.
- A line the bash parser rejects, such as a PowerShell one, is split by a heuristic instead, without its nested commands.

### Skill globs

Used by `skill`, `started` and the `pattern` of `forbidden_skills`. A skill glob is compared with the whole full name
of the skill, with case on every platform:

- `*` matches any text, colons included; every other character matches itself.
- A name without a colon matches the skill bare or inside any plugin: `spec` matches `spec` and `polix:spec`.
- A leading colon matches only the bare skill: `:spec` matches only `spec`.
- Any other colon pins the plugin: `polix:spec` matches only `polix:spec`.

## How an event is evaluated

The shortcuts `forbidden_skills`, `protected_branches`, `exec_on_start`, `format_on_edit`, `format_on_save` and
`check_on_stop` are already entries of `on` by then, in the [order of the expanded entries](#order-of-the-expanded-entries), and those of
`check_on_save` are entries of `githooks.pre_commit`.

1. The built-in protection comes first: nobody writes the state of polix, even without a workflow.
2. With a valid file, [`protected_files`](#protected_files) and [`forbidden_commands`](#forbidden_commands) come
   next, also on the edits of files git ignores, never on an edit outside the repository. The first protection that
   denies ends the evaluation.
3. Edits outside the repository skip the entries. Edits of files git ignores do not: the entries apply to them.
4. The entries of the event run in order. An entry applies when its `when` holds and its `unless` does not, and
   then carries out its verb, unless the repeat rules of that verb skip it.
5. The first entry that actually blocks (a `block`, or a failing `run` where a run blocks, not let through by the
   loop guard) ends the evaluation: the entries after it do not run. The order is the priority, and the AI gets one
   failure per answer. An entry after a `block` without `when`, `unless` or `once` would never run, so
   `polix config check` reports it at its line, as `never runs: the entry of line M always blocks the event`;
   `stop` and `subagent_stop` are left out, since the loop guard lets the later entries run.

An invalid file blocks `pre_edit`, `pre_command` and `pre_commit` with its problems (fail closed), except the main
session editing `polix.yaml` or running `polix config check`, `polix config fmt --check`, `polix update`,
`polix doctor` or `polix version`, with no command substitution nor redirection but `2>&1`; on the other events it
only warns, so a broken file never traps a stop in a loop. Its protected files and forbidden
commands do not apply then: only the built-in protection does, and an edit outside the repository or of a file git
ignores goes through. The details are in
[polix.md](polix.md#how-the-entries-of-an-event-are-evaluated).
