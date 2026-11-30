# Version

## Concept

The version is what polix knows of its own releases: a `Version` as polix writes it (1.2.3, 1.2.3-rc1), the `Cache`
of the last check of the latest release and of the last update that failed, and an `Update` as it is asked. It
decides when the session start hook asks for the latest release and how an update is carried out.

It is not the download nor the install of a binary, which are the job of the adapters and of the use case update.
It is not the version of the schema of polix.yaml either (`workflow.Workflow.Version`), only the problems of a
workflow that may come from a newer polix.

## Language

- **Release**: a version other than 0.0.0; a development build ("dev") is none.
- **Pre-release**: the part after the dash, made of letters, digits and dots (`Pre`).
- **Latest**: the latest release the cache knows.
- **Check**: asking for the latest release, at most once every `CheckEvery`.
- **Failed update**: an update of the session start hook that failed, retried after `RetryAfter`.
- **Problems**: the problems of a workflow as one text, one per line.
- **Needs newer**: problems that may come from a newer polix than the running one.

## Invariants

- A version has no negative number and a pre-release of letters, digits and dots only: `Version.Valid` reads `Major`,
  `Minor`, `Patch` and `Pre`.
- The latest release of a cache is empty or a version like 1.2.3: `Cache.Valid` reads `Latest`.
- What the file of the cache loads is never a cache with the error of its reading, nor a cache without its file, and
  the cache is valid: `Loaded.Valid` reads `Cache`, `Exists` and `Err`.
- An update knows the version and the path of the running binary: `Update.Valid` reads `Running` and `Exe`.

The errors are plain errors; `ErrReplace` marks an update whose binary could not take the place of the running one.

## Operations

- `Version.Compare(o)`: -1, 0 or 1; a pre-release is lower than its release, and pre-releases compare as text.
- `Version.IsRelease()`: whether the version is not 0.0.0.
- `Version.String()`: the version without a leading v.
- `Cache.Loaded(exists, err)`: what the file of the cache loads; an empty cache with why when it cannot be read or
  decoded or the cache is not valid.
- `Loaded.Fail(err)`: the copy with an empty cache and `err`.
- `Cache.Saw(now, running, latest)`: the copy that knows `latest`; the time of the check is recorded, and an earlier
  failure forgotten, only when `running` is that release or a later one.
- `Cache.Fail(now)`: the copy that records an update failed at `now`.
- `Cache.ShouldCheck(now, running, rejected)`: whether the session start hook asks for the latest release: never for
  a development build nor within `RetryAfter` of a failure; when the last check is older than `CheckEvery`, when a
  newer release is known, or when `rejected` needs a newer polix.
- `Problems.NeedsNewer()`: whether the problems say polix requires a newer one, name a later version of the schema,
  or name something unknown that is not a name this polix knows.
- `Update.Latest()`, `Update.Silent()`, `Update.Records()` and `Update.Installs()`: whether the update goes to the
  latest release, does and says nothing, records its failure in the cache, and may install a binary.

The time comes as a parameter: the domain never reads the clock.

## Policies

- `Problems.NeedsNewer` reads the domain `workflow`: an unknown name is not a sign of a newer polix when
  `workflow.Problem.Known` says it is a name this polix knows.
- `Cache.ShouldCheck` reads the error of the running binary on the workflow of the repository through
  `Problems.NeedsNewer`.

## References

- `workflow.Problem`: each line of the problems of a workflow, read by `NeedsNewer`; the version holds no workflow.
