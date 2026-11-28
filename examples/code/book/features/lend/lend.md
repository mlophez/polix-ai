# LendBook

Marks a book of `books.yaml` as lent. It is a command in the sense of CQRS: it loads the aggregate, runs one
operation on it and stores it whole. It belongs to the reference module `examples/code/`, which follows the target
architecture of the document "Software Architecture for IA" and which polix does not ship.

## Trigger

```
lend <id>
```

- `<id>`: the id of the book, one word.

The command is not wired in `cmd/polix`, and nothing outside `examples/code/` imports it (GOARCH-50). A real slice
is wired there: `cmd/polix` builds each adapter once and adds to the parent command of its noun
`booklend.Command(booklend.In{Store: booklend.Store{Books: books, Authors: authors}, Kit: kit.System(), Port:
booklend.Port{NotifyLoan: booklend.NotifyLoan(os.Stdout)}})`, where `books` and `authors` are the repositories of one
technology, `bookyaml.Repository{Dir: dir}` and `authoryaml.Repository{Dir: dir}`, or their SQLite ones on a `*sql.DB`.

## Injected

The entry `In` has injected the three kinds of dependency a use case may have, and nothing else; the logic has none:

- Its own Store: `Store`, declared in `lend_in.go`, with only the repositories it uses (GOARCH-53). `Books`, a
  `book.Repository`, loads and saves the book, the aggregate of its domain. `Authors`, a
  `store.Getter[author.ID, author.Author]`, reads the author of another module to check that it exists: as a Getter,
  the compiler keeps the command from saving it.
- The Kit of `internal/platform/kit`: `kit.Kit`, a struct of injectable functions every use case may need: `Now`,
  which gives the date of the loan to the domain, and `Log`, the logger. `cmd/polix` passes `kit.System()` and the
  tests `kit.Fixed(at)`.
- Its own Port: `Port`, a struct of injectable functions, one per capability: `NotifyLoan`, which the output gives.

## Entry

`In.Run` parses the argument into a `book.ID`, then gets the book from `Store.Books` and its author from
`Store.Authors`, asks `Kit.Now()`, calls the logic `Lend`, saves the copy it returns in `Store.Books`, tells it through the
Port and logs it at level Debug. It saves and tells nothing when a step before fails. When the Port fails after the
Save, the book stays lent and the command fails with `book <id> is lent but was not notified: <error>`; a
retry prints `<id> was already lent` and does not tell it again. It translates the domain errors to the CLI:

- `book.ErrAlreadyLent`: prints `<id> was already lent` and exits with 0.
- `book.ErrNotFound`: fails with `no book <id>`.
- `author.ErrNotFound`: fails with `book <id> has an author that does not exist`.
- `book.ErrInvalidID` and `book.ErrOtherAuthor`: fail with the error of the domain.

On success it prints `<id> lent`.

## Logic

`Lend(b, by, at)` is a pure function: no context, no repository, no clock, no Port. It takes the book, its
author and the date the entry loaded, returns `book.ErrOtherAuthor` when `by` is not the author of `b`, and otherwise
calls `b.Lend(at)`, which checks the invariants and returns a copy lent at that date or `ErrAlreadyLent`. It is
tested with domain values, without doubles.

## Port and output

`Port` declares what the slice needs from outside that no repository gives, as a struct of injectable functions,
one field per capability, so it never becomes a large interface nor a large object: today only `NotifyLoan` of one
lent book. The output gives one function per field: `NotifyLoan(w)`, the PortAdapter, returns the function that
writes `<id> lent at <date>` (RFC 3339) to `w`. It uses no repository: the entry has those injected itself.
`Port` is declared in `lend_in.go`, where the entry calls it; the tests pass their own functions, without doubles of
an interface.

## Data of other domains

- The module `author`, through `Store.Authors`, a `store.Getter` of it: `Get` of the author of the book, to check
  that it exists. It reads no table nor file of the authors directly.
