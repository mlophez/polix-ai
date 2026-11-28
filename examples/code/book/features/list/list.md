# ListBook

Lists the books of the library, ordered by id, with the name of their author: the available ones, or all of them
with `--all`, and only those of a tag with `--tag`. It is a query in the sense of CQRS: it only reads, through its
Port, which filters in the storage and joins two modules into one ReadModel. It belongs to the reference module
`examples/code/`, which follows the target architecture of the document "Software Architecture for IA" and
which polix does not ship.

## Trigger

```
list [--tag <tag>] [--all]
```

- `--tag`: only the books with this tag, one word.
- `--all`: the lent books too; without it only the available ones.

The command is not wired in `cmd/polix`, and nothing outside `examples/code/` imports it (GOARCH-50). A real slice
is wired there: `cmd/polix` adds
`booklist.Command(booklist.In{Kit: kit.System(), Port: booklist.Port{LoadBooks: load}})` to the parent command of its
noun. `load` is the PortAdapter of the technology the library is stored on, the same as the repositories of the
commands: `booklist.LoadBooksYAML(dir)` with the folder of the yaml files, or `booklist.LoadBooksSQLite(db)` with the
database.

## Injected

The entry `In` has injected the same kinds of dependency as a command, only those it uses, and nothing else:

- No Store. A query lists through its Port, never through a repository, so no repository grows a `Find`. A query
  that shows one aggregate would declare a `Store` with only `store.Getter` fields, so the compiler keeps it from
  writing, and would never call `Get` once per row (GOARCH-53).
- The Kit of `internal/platform/kit`: `kit.Kit`, of which it uses `Log`.
- Its own Port: `Port`, a struct of injectable functions, one per capability: `LoadBooks`, named for what the
  business asks, which the output gives.

## Entry

`Command` receives the `In` already built. `In.Run` parses the flags into `Criteria`: the tag through `book.NewTag`,
which fails with `book.ErrInvalidTag` before the Port is asked, and `All`. It loads the books that meet them through
`Port.LoadBooks` and logs how many there are at level Debug. `Command` prints each view with `View.Line`, as
`[ ] b by Ana (novel)` or `[x] a`, then `<n> books`, and exits with 0. An error of the Port fails the command.

## Logic

The filter and the order are not logic of the slice: they belong to the storage, through the `Criteria`. What the
storage cannot do is the rendering, `View.Line`, a pure function: `[x]` when lent and `[ ]` when available, the id,
`by <name>` when the author is known, and the tags between parentheses.

## Port and output

`Port.LoadBooks(ctx, c)` is named for what the business asks, never for its technical shape. It takes `Criteria`, never
a technology: no folder, no table. The output gives one PortAdapter per technology, each built with its storage. Both
load the books straight into `[]View`, the ReadModel, without the aggregates nor the repositories. Both keep the books
that meet the `Criteria`, join the name of each author, empty when the author is not in the library, and order them by
id:

- `LoadBooksYAML(dir)`, in `list_out.go`, reads the rows of `bookyaml.Table` and `authoryaml.Table`, the schema each
  yaml adapter exports, and filters, joins and orders them in Go. It keeps no copy of their format: a change of a
  `Row` breaks it at compile time.
- `LoadBooksSQLite(db)`, in `list_out_sqlite.go`, runs one query, `books LEFT JOIN authors` with a `WHERE` and an
  `ORDER BY`. It is written against the tables the `Schema` of each SQLite adapter creates, so the filter, the join
  and the order run in the database. The compiler cannot check a column named in SQL: its test can.

Neither uses a `Repository` of an adapter (GOARCH-9). Without the yaml files there are no books nor authors, and a file
that is not yaml is an error that names it. Without the tables of the Schemas the query fails, since `cmd/polix`
creates them before any use case.

Its test writes one library with the repositories of `book` and `author` on each technology, and runs the same cases
on both PortAdapters. A change of a format or of a schema fails it.

## Data of other domains

- The authors of the module `author`, to join the name of the author of each book: the `ID` and `Name` of
  `authoryaml.Table` in `LoadBooksYAML`, and the columns `id` and `name` of the table `authors` in `LoadBooksSQLite`.
