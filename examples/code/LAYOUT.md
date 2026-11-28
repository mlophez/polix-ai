# Layout of the reference module

`examples/code/` is a small fictional library, with the domains `book` and `author`. It shows the AI the target
architecture of the document "Software Architecture for IA" (`docs/architecture.md`, "The reference module"). It sits
outside `internal/`, beside the other examples of the repository, but it is a package of the same Go module, so it
imports `internal/platform/` as the product does. This
file gives its folders, what each file holds and who may import whom. The rules it cites live in
`ai/rules/architecture.yaml`, and `tests/architecture` checks them.

## Folders

```
examples/code/
  LAYOUT.md                      this file
  <noun>/                        a domain (book, author): what the business is, without I/O
    <noun>.go                    the aggregate, its value objects, its statuses and its domain errors
    repository.go                Repository, an alias of store.Repository of internal/platform/store
    adapters/<technology>/       one package per technology (yaml, sqlite): the storage of the noun
      <technology>.go            the schema it exports (Table and Row in yaml, Schema in SQL) and Repository
    features/<verb>/             a use case, a vertical slice: a command (lend) or a query (list)
      <verb>_in.go               the entry: Command, its Store, In (Store, Kit, Port), the Port, Run, and Criteria
      <verb>_logic.go            the pure logic, on domain values; the ReadModel of a query
      <verb>_out.go              the PortAdapters: one function per field of the Port, built with what it needs
      <verb>_out_<technology>.go the PortAdapters of a query on another technology (list_out_sqlite.go)
      <verb>.md                  the document of the use case
      <verb>_<kind>_test.go      the tests of each kind, next to it
```

- A folder holds one kind of thing: a domain, a use case, or the adapter of one technology (GOARCH-1).
- A use case lives in the folder of the noun it changes or shows, `<noun>/features/<verb>/`, never in another one.
  `list` shows books, so it lives in `book/` even though it also reads the authors.
- Each domain has the same shape: its aggregate, its `Repository` and its `adapters/<technology>/`.
- The Kit (the clock and the logger) is shared by every use case. It lives in `internal/platform/kit/`, since it has no
  domain.
- The contract of a repository is generic and has no domain either: `store.Repository[ID, T]` (Get, Save, Delete)
  and `store.Getter[ID, T]` (Get) live in `internal/platform/store/`. A domain names its own with an alias,
  `type Repository = store.Repository[ID, Book]`, so it never declares an interface where a `Find` could grow.

## The Store of a use case

Each use case declares its own `Store` in its in file, with the repositories it uses and nothing else (GOARCH-53):

```go
type Store struct {
	Books   book.Repository                        // saves the aggregate of its own domain
	Authors store.Getter[author.ID, author.Author] // only reads another domain
}

type In struct {
	Store Store   // its own: the repositories it uses
	Kit   kit.Kit // shared: the clock and the logger
	Port  Port    // its own: what no repository gives
}
```

- A field of `Store` is a `store.Repository` or a `store.Getter`, never a client, a Port nor the Kit.
- A use case has the `Repository` of the aggregate of its own noun at most, and a `Getter` of every other one it
  reads: the compiler keeps it from saving another domain.
- A query that lists has no `Store`: it loads through its Port. One that shows one aggregate has only `Getter` fields,
  so the compiler keeps it from writing.
- `In` holds only `Store`, `Kit` and `Port`, each only when the use case uses it.
- Every field of `In`, `Store` and `Port`, and of `kit.Kit`, is required: a literal of them names every field and
  sets none to nil (GOARCH-54), so a field added to a Port and never wired fails `go test`, not a run.
- `cmd/` fills each `Store` with the adapters of one technology. A test fills it with doubles, or with the adapters
  of each technology to run the slice end to end.

## What changes together

Each kind of knowledge lives in one place, so that a change touches one folder:

- **A business rule** inside one aggregate goes in `<noun>/<noun>.go`, as an operation or an invariant. A rule
  across aggregates goes in the logic of the use case that needs it.
- **What a use case does** is in its folder: entry, logic, PortAdapters, document and tests.
- **The format of the storage** of a noun is in its `adapters/<technology>/`, and nowhere else. It is exported once,
  as the contract the queries read:
  - on yaml, as `Table` and `Row`: changing a `Row` breaks every query that reads it at compile time;
  - on SQL, as the DDL of `Schema`: the queries write their SQL against its tables, and their test, which writes
    them with the `Repository`, fails when a column changes, since the compiler cannot check a column named in SQL.
- **How to talk to a technology without a domain** (an atomic write, an HTTP client) is in `internal/platform/`.

## Imports

The direction of every import follows the depth (GOARCH-9). Lower levels never know the ones above them:

```
cmd/ ─────────> features/<verb>/  (in, logic, out)
                   │ in ─────────> domains, internal/platform/store (its Store)
                   │ logic ──────> domains
                   │ out ────────> adapters/<technology> (only its schema) ──> domains
                   │                                    └──> internal/platform/
                   └ (all) ──────> internal/platform/ (logic: only the pure libraries)
```

- **A domain** (`<noun>/`) imports other domains, the standard library and the pure libraries of
  `internal/platform/` (glob, semver, shell, store, text, yamlfmt; GOARCH-41). It never imports a use case nor an
  adapter. `book` imports `author` for `author.ID` and `author.NewID`: it references another aggregate by its ID,
  never by embedding it.
- **`<verb>_in.go`** imports the domains, `internal/platform/store`, `internal/platform/kit`, `internal/platform/cli`
  and cobra. It never imports an adapter nor another use case.
- **`<verb>_logic.go`** imports only the domains and the pure libraries of `internal/platform/`. It has no context, no
  Store, no Kit, no Port and no I/O.
- **`<verb>_out.go`** imports the domains, `internal/platform/`, third parties and the adapters packages of any
  module. It may use only the schema they export (`Table` and `Row`), never their `Repository` (GOARCH-9). The entry
  reaches a repository through its Store, so a write never bypasses it. A PortAdapter on SQL takes a `*sql.DB`
  and needs no adapter import: its SQL names the tables of the `Schema`.
- **An adapters package** (`<noun>/adapters/<technology>/`) imports the domains, `internal/platform/` and the driver
  of its technology. It never imports a use case nor another adapters package (GOARCH-9). It declares only exported
  structs with their methods, and unexported helpers (GOARCH-46). It builds the aggregate only with
  `Rehydrate<T>` (GOARCH-51). A file adapter writes through `file.Write` (GOARCH-52). A database adapter writes each
  aggregate in one transaction and takes a `*sql.DB` already open: `cmd/` opens it once, with the driver, and passes
  it to the `Schema` and the `Repository` of every module.
- **A use case** is never imported by another use case. Only `cmd/` and `tests/` would import one.
- **The tests** (`_test.go`) of a use case may import the adapters and the driver (`modernc.org/sqlite`), so they
  run the slice on real storage, once per technology. The test of a query writes its storage with the repositories of
  the modules it reads.
- **The driver** of a database is imported only by `cmd/` and the tests, never by an adapter nor a use case. They
  take a `*sql.DB`, so the driver can change without touching them.
- **Nothing outside `examples/code/`** imports it, `cmd/` included (GOARCH-50), and `internal/platform/` never
  imports it (GOARCH-42).

## Names

- A use case is imported as `<noun><verb>` (`booklend`), and an adapters package as `<noun><technology>`
  (`bookyaml`, `booksqlite`). importas enforces both aliases.
- An aggregate is built only by `New<T>`, which only the logic calls, and by `Rehydrate<T>`, which only the adapters
  of its noun call (GOARCH-51).
- A field of a Port is named for what the use case asks, in the words of the business (`LoadBooks`, `NotifyLoan`).
  It is never named for its technical shape (`Views`, `Rows`, `Query`). Its PortAdapter in `<verb>_out.go` has the
  same name, plus the technology when the slice has one per technology (`LoadBooksYAML`, `LoadBooksSQLite`).

## How to grow it

- **A new domain:**
  - add `<noun>/<noun>.go`, `repository.go` with its alias of `store.Repository`, and `adapters/<technology>/` with
    its schema and its `Repository`;
  - nothing else changes: each use case that uses it adds a field to its own `Store`.
- **A new command:**
  - add `<noun>/features/<verb>/`, with its in, logic and out files and its document, and its `Store` with the
    repositories it uses;
  - add an operation to the aggregate when the rule holds inside it.
- **A new query:**
  - add `<noun>/features/<verb>/`, whose Port takes `Criteria` and whose `_out.go` reads the `Table` of the modules it
    needs;
  - never add a `Find` to a `Repository`;
  - list the modules it reads in its document, between backquotes under "Data of other domains" (GOARCH-55).
- **A new technology:**
  - add `<noun>/adapters/<technology>/` beside the existing one, with its schema and its `Repository`, to every
    module;
  - add a `<verb>_out_<technology>.go` to each query that reads it, since a query depends on the technology it reads;
  - leave the commands untouched: they reach the storage only through their Store, which `cmd/` fills with the
    adapters of the technology;
  - run the tests of the commands and the queries on every technology (`TestCommandLendsOnEveryTechnology`,
    `TestLoadBooksFiltersAndJoinsTheAuthors`).
- **A new capability of a use case:** add a field to its Port, and its function to `<verb>_out.go`.
