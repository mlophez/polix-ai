# Layout of the reference module

`examples/code/` is a small fictional library, with the domains `book` (the catalog), `loan` (the circulation of each
book) and `author`. It shows the AI the target
architecture of the document "Software Architecture for IA" (`docs/architecture.md`, "The reference module"). It is
laid out as the root of the repository: `internal/app/` holds its domains, `internal/platform/` the bricks of its
technology (`store` and `kit`, which only it uses) and `cmd/` its composition root. It is a package of the same
Go module, so it also imports the libraries of the root `internal/platform/` (`cli`, `file`) as the product
does. Below, a path without a prefix is relative to `examples/code/`. This file gives its folders, what each file
holds and who may import whom. The rules it cites live in `ai/rules/architecture.yaml`, and `tests/architecture`
checks them.

## The idea: share the bricks, isolate the assembly

- **The bricks** are pure and shared. In the domain: the aggregate and its operations, the value objects and the
  policies. In its `internal/platform/`: the contracts of the storage and the skeleton of a command (`store`) and the
  Kit (`kit`).
- **A use case only assembles bricks.** Its logic is a composition of policies and operations of the domain, and
  GOARCH-56 checks that it writes no business rule of its own; its Run gives its steps to a skeleton.
- **The use cases compose without knowing each other**: a command names in its Port what happened (`Opened`), and
  the composition root (`cmd/library`) wires there the `Run` of the use case that follows it (NotifyLoan). Only the
  composition root knows that the one follows the other.

## Modeling: from the language to the aggregates and the use cases

The code is segmented by the language of the business, and bounded by its invariants. The rules MODEL-1 to MODEL-6 of
`ai/rules/modeling.yaml` say it; the review checks them, and GOARCH-53 checks their mechanical part. To model a new
need, in this order:

1. **Write the words of the business.** Nouns with an identity and a life of their own, verbs a user asks, "must"
   and "cannot", states. Each verb is a use case (`lend`, `return`, `list`); each "cannot" an operation or a policy
   with its domain error (`ErrAlreadyOpen`, `ErrOtherAuthor`); each state a status (`open`, `closed`). A word of the
   business with no place in the code is a missing concept (MODEL-1).
2. **List each invariant with the fields it reads.** "A book has at most one open loan" reads the status of the loan;
   "the author given is the author of the book" reads the book and the author.
3. **Group the fields that one invariant must check at once: that group is an aggregate** (MODEL-2). The status of a
   loan is read by no rule of the catalog, and it changes far more often, so it is its own aggregate, `loan.Loan`,
   apart from `book.Book`, even though the language says "a lent book".
4. **A rule across aggregates that need not hold at once is a policy** of the domain that owns it (MODEL-4):
   `book.WrittenBy` reads a book and an author, checked when a loan opens.
5. **Check each command against the aggregates: it changes one** (MODEL-3, GOARCH-53). `lend` changes the loan and
   only reads the book and the author. A command that must change two shows a wrong boundary, or a second use case
   that follows the first.
6. **An aggregate that exists for every entity of another takes its identity** (MODEL-5): the loan of a book is keyed
   by the book, and its repository gives it closed at version 0 before its first Save.

## Vocabulary

The module speaks the vocabulary of hexagonal architecture and of vertical slices, and no other
(`docs/architecture.md`, "The reference module", says where each piece comes from and which deviations are
deliberate):

- **Slice**: a use case, `internal/app/<noun>/features/<verb>/`. It never imports another slice.
- **Inbound port**: `In` and its `Run`, what the use case offers, in values of the domain.
- **Inbound adapter**: `Command`, which adapts the CLI to `Run`.
- **Outbound ports**: `Store` (its repositories) and `Port` (its functions), what the use case needs from outside.
- **Outbound adapters**: what implements them: the adapters packages for the repositories, the functions of the out
  files for the `Port`.
- **Logic**: the composition of functions of the domain (GOARCH-56). **Read model**: the flat struct of a query.
- **Composition root**: `cmd/library`.

`<verb>_in.go` is the inbound side of the hexagon and `<verb>_out.go` the outbound side.

## Folders

```
examples/code/
  LAYOUT.md                          this file
  cmd/library/                       the composition root: picks the technology, wires and chains every use case
  internal/app/
    <noun>/                          a domain (book, loan, author): the bricks of the business, without I/O
      <noun>.go                      the aggregate, its value objects, its statuses and its domain errors
      policy.go                      the rules across aggregates that this domain owns, as pure functions
      filter.go                      the specification of the queries of what it holds (Filter and its Match)
      repository.go                  Repository, an alias of store.Repository of internal/platform/store
      adapters/<technology>/         one package per technology (yaml, sqlite): the storage of the noun
        <technology>.go              the schema it exports (Table and Row in yaml, Schema in SQL) and Repository
    <noun>/features/<verb>/          a use case, a vertical slice: a command (open), a query (list) or one that follows
      <verb>_in.go                   the inbound side: Command, In and Run, and the outbound ports Store and Port
      <verb>_logic.go                the logic of a command: a composition of functions of the domain (GOARCH-56)
      <verb>_out.go                  the outbound adapters, one per field of the Port, and the format of the channel
      <verb>_out_<technology>.go     the outbound adapters of a query on another technology (list_out_sqlite.go)
      <verb>.md                      the document of the use case
      <verb>_<kind>_test.go          the tests of each kind, next to it
  internal/platform/                 the bricks of the technology, one library per folder, without domain
    store/                           Repository, Getter, ErrConflict and Update, the skeleton of every command
    kit/                             Kit: the clock and the logger every use case receives
```

- A folder holds one kind of thing: a domain, a use case, the adapter of one technology or the composition root.
- A use case lives in the folder of the noun it changes, shows or follows, `internal/app/<noun>/features/<verb>/`:
  `lend` changes a loan, so it is `loan/features/open` (OpenLoan); `list` shows books, so it is `book/features/list`.
  The command of the CLI keeps the word of the library (`lend`, `return`).
- Each domain has the same shape: its aggregate, its `Repository` and its `adapters/<technology>/`.
- A file is created only when it has something: a use case without a Port has no out file (`open`).

## The domain: the bricks of the business

- **The aggregate** is always valid: only `New<T>` (creation, called by the logic) and `Rehydrate<T>` (what was
  stored, called by the adapters of its noun) build it (GOARCH-51), and it changes only through its operations, which
  return a valid copy or a domain error.
- **A value object** is opaque: `type ID struct{ v string }`, built only by `NewID`, with `String` for its text.
  `book.ID("x y")` does not compile, so no code builds an invalid one (GOARCH-25 and GOARCH-27 admit it).
- **The version** of an aggregate is how many times it was saved: 0 until the first Save. `Rehydrate` sets it and
  the repository checks it on Save.
- **A policy** is a rule across aggregates, a pure function of the domain that owns it: `book.WrittenBy(b, a)`. It
  returns an error, never a bool, so the logic composes it without a condition. Any use case composes it, so no use
  case writes it again.
- **A filter** of a query is a specification of the domain: `book.Filter`, whose `Match` is the one definition of
  which books a list shows. Every query of books uses it.

## The storage: Repository and version

- `store.Repository[ID, T]` has only `Get`, `Save` and `Delete`; `store.Getter[ID, T]` only `Get`. A domain names
  its own with an alias, `type Repository = store.Repository[ID, Book]`, so it never declares an interface where a
  `Find` could grow.
- `Save` stores the whole aggregate in one write (a transaction in SQL, one file in yaml). It adds an
  aggregate of version 0 and replaces one of version n only while the stored one is still n; otherwise it stores
  nothing and returns `store.ErrConflict`.

## The use cases: the assembly

### The Store of a use case

Each use case declares its own `Store` in its in file, with the repositories it uses and nothing else (GOARCH-53):

```go
type Store struct {
	Books   book.Repository                        // saves the aggregate of its own domain
	Authors store.Getter[author.ID, author.Author] // only reads another domain
}

type In struct {
	Store Store   // its own: the repositories it uses
	Kit   kit.Kit // shared: the clock and the logger
}
```

- A field of `Store` is a `store.Repository` or a `store.Getter`, never a client, a Port nor the Kit, and never
  embedded.
- A use case has the `Repository` of the aggregate of its own noun at most, and a `Getter` of every other one it
  reads: the compiler keeps it from saving another domain.
- `In` holds only `Store`, `Kit` and `Port`, each only when the use case uses it.
- Every field of `In`, `Store` and `Port`, and of `kit.Kit`, is required: a literal of them names every field and
  sets none to nil (GOARCH-54), so a field added to a Port and never wired fails `go test`, not a run.

### A command

- `Command` is the inbound adapter of the CLI: it parses the input into value objects, runs `In.Run`, and translates the
  result and each domain error into what the CLI prints. Another channel wraps the same `Run`.
- `In.Run` knows no channel and returns a domain value or a domain error. It runs on the skeleton `store.Update`,
  which fixes the order load, decide, save and runs the three again on `store.ErrConflict`, up to `store.Tries`:
  the use case gives only its `load` (through its Store), its `decide` (the pure logic) and its `save`.
- The logic is a composition of functions of the domain in the monad of the error, as in functional programming
  (`open = writtenBy >=> open`), and nothing else (GOARCH-56). Its body is only:
  - bindings `x, err := f(a, b)` of one call to a policy or an operation of a domain;
  - checks `if err != nil { return <zero>, err }`;
  - a final `return` of a call or of the results of the steps.

  The arguments of a call are parameters or results of earlier steps: no literal, no field, no operator. A
  condition on a field or an error of its own fails the check, so a new rule can only go to the domain, and the
  logic only decides the order of the steps.
- A use case that decides nothing has no logic file: a query, or one that follows another.
- What follows a command is a field of its Port named for what happened (`Opened func(ctx, loan.Loan) error`), never
  for who follows it. `Run` calls it once the aggregate is saved, and its error is a warning of the Kit: what follows
  never undoes the command, and nothing tries it again. When a notice must never be lost, that module needs an
  outbox; this one does not.

### A query

- A query that lists has no `Store`: it loads through its Port, whose field is named for what the business asks
  (`LoadBooks`) and takes a `Filter` that composes the specification of each domain it filters (`book.Filter`, the
  tag; `loan.Filter`, the lent books too), never a technology.
- The `Match` of each specification is its one definition. An outbound adapter filters in the storage when it can (a
  `WHERE`) and with `Match` when it cannot (yaml), and its test checks every technology against `Match`.
- Its read model (`View`) is declared in its in file, next to the Port that returns it, in values of the domain, and
  the format of the channel (`line`, how a view is printed) is in an out file (`list_out_cli.go`): it is no rule.
- Its outbound adapter reads the storage of the modules it joins through the schema their adapters export (`Table` and
  `Row`, or the DDL of `Schema`), never their `Repository`, and lists them between backquotes under
  "Data of other domains" in its document (GOARCH-55).

### A use case that follows another

- A use case that follows another (`notify`) has an ordinary `In.Run`, which takes the domain value the first
  returned (the open loan). It never imports the use case it follows, nor that one it.
- It returns the error of its effect as it is: the command it follows logs it.

## The composition root: `cmd/library`

The only place that knows every piece. It opens the storage of one technology and builds each adapter once, wires each
use case to its `Store`, the Kit and its `Port`, and chains the use cases: it wires the `Run` of the one that follows
into the Port of the one it follows (`loanopen.Port{Opened: notify.Run}`). It is the process of the library, read in
one place.

## Imports

The direction of every import follows the depth (GOARCH-9). Lower levels never know the ones above them:

```
cmd/library ──> features/<verb>/ (in, logic, out), adapters/<technology>, internal/platform/kit
features/<verb>/  in ─────> domains, internal/platform/ (store, kit), cli of the root
                  logic ──> domains and the pure libraries that GOARCH-41 allows
                  out ────> adapters/<technology> (only its schema) ──> domains, internal/platform/
domains ────────> other domains, internal/platform/store
```

- **A domain** imports other domains, the standard library, `store` and the pure libraries of the root
  `internal/platform/` (GOARCH-41). It never imports a use case nor an adapter. `book` imports `author` for
  `author.ID`: it references another aggregate by its ID, never by embedding it.
- **A use case** is never imported by another use case: only the composition root imports one.
- **An adapters package** imports the domains, the libraries of both `internal/platform/` and the driver-free
  `database/sql`. It never imports a use case nor another adapters package. It declares only exported structs with
  their methods, and unexported helpers (GOARCH-46). It builds the aggregate only with `Rehydrate<T>`, and its value
  objects only with their `New<Type>` (GOARCH-51). A file adapter writes through `file.Write` (GOARCH-52).
- **The driver** of a database (`modernc.org/sqlite`) is imported only by the composition root and the tests.
- **Nothing outside `examples/code/`** imports it (GOARCH-50), and no library of either `internal/platform/`
  imports `internal/app/` nor another library (GOARCH-42, GOARCH-48).

## Names

- A use case is imported as `<noun><verb>` (`loanopen`), and an adapters package as `<noun><technology>`
  (`bookyaml`, `booksqlite`). importas enforces both aliases.
- A field of a Port is named for what the use case asks, in the words of the business (`LoadBooks`, `TellLoan`),
  never for its technical shape (`Views`, `Rows`, `Query`). Its outbound adapter has the same name, plus the technology
  when the slice has one per technology (`LoadBooksYAML`, `LoadBooksSQLite`).

## How to grow it

- **A new domain:** add `internal/app/<noun>/<noun>.go`, `repository.go` with its alias of `store.Repository`, and
  `adapters/<technology>/` with its schema, its `Repository` (with the version) .
- **A new rule across aggregates:** a function in `policy.go` of the domain that owns it, never in a logic file.
- **A new command:** add `internal/app/<noun>/features/<verb>/` with its in and logic files and its document; its
  `Run` gives load, decide and save to `store.Update`. Add the operation to the aggregate. Wire it in
  `cmd/library`.
- **A use case that follows a command:** add `internal/app/<noun>/features/<verb>/` with an `In.Run` that takes the
  domain value of the command, and wire its `Run` into the Port of the command in `cmd/library`. When the command has
  no field for it yet, add one named for what happened. Never import the one from the other.
- **A new query:** add `internal/app/<noun>/features/<verb>/`, without logic, whose Port takes the `Filter` of the
  domain (a new filter goes to the domain, with its `Match`), whose `_out.go` reads the `Table` of the modules it
  needs, and whose test checks every technology against `Match`. Never add a `Find` to a `Repository`.
- **A new technology:** add `internal/app/<noun>/adapters/<technology>/` beside the existing one to every module, a
  `<verb>_out_<technology>.go` to each query, and its branch to `open` of `cmd/library`. The commands and the
  use cases that follow them stay untouched.
