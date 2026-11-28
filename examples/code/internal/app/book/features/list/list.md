# ListBook

Lists the books of the library, ordered by id, with the name of their author and whether they are lent: the ones in
the library, or all of them with `--all`, and only those of a tag with `--tag`. It is a query in the sense of CQRS: it
only reads, through its Port, which filters in the storage and joins three modules into one read model. It belongs to
the reference module `examples/code/`, which polix does not ship.

## Trigger

```
list [--tag <tag>] [--all]
```

- `--tag`: only the books with this tag, one word.
- `--all`: the lent books too; without it only the ones in the library.

The composition root `examples/code/cmd/library` wires it: `booklist.Command(booklist.In{Kit: k, Port:
booklist.Port{LoadBooks: load}})`, where `load` is the outbound adapter of the technology the library is stored on, the
same as the repositories of the commands: `booklist.LoadBooksYAML(dir)` with the folder of the yaml files, or
`booklist.LoadBooksSQLite(db)` with the database.

## Injected

The inbound port `In` has injected the same kinds of dependency as a command, only those it uses, and nothing else:

- No Store. A query lists through its Port, never through a repository, so no repository grows a `Find`.
- The Kit of `examples/code/internal/platform/kit`: `kit.Kit`, of which it uses `Log`.
- Its own Port: `Port`, with `LoadBooks`, named for what the business asks, which the out files give.

## Inbound port and adapter

`Command` receives the `In` already built. `In.Run` parses the flags into a `Filter`: the tag through `book.NewTag`,
which fails with `book.ErrInvalidTag` before the Port is asked, into `book.Filter`, and `--all` into `loan.Filter`. It
loads the books that meet it through `Port.LoadBooks` and logs how many there are at level Debug. `Command` prints each
view with `line`, as `[ ] b by Ana (novel)` or `[x] a`, then `<n> books`, and exits with 0. An error of the Port fails
the command.

## Logic

None: ListBook decides nothing. Its `Filter` composes the specification of each domain it filters, and holds no rule:
a book meets it when it meets `book.Filter.Match` (it has the tag, if one is asked) and `loan.Filter.Match` (its loan is
closed, unless `All`). The read model `View`, in values of the domain, is declared in the in file next to the Port, and
`line`, the format of the CLI (`[x]` when lent and `[ ]` when in the library, the id, `by <name>` when the author is
known, and the tags between parentheses), in `list_out_cli.go`.

## Outbound adapters

`Port.LoadBooks(ctx, f)` is named for what the business asks, never for its technical shape. It takes the `Filter`,
never a technology: no folder, no table. The out files give one outbound adapter per technology, each built with its
storage. Both load the books straight into `[]View`, the read model, without the aggregates nor the repositories. Both
keep the books that meet the `Filter`, join the name of each author, empty when the author is not in the library, and
the status of its loan, closed when the book was never lent, and order them by id:

- `LoadBooksYAML(dir)`, in `list_out.go`, reads the rows of `bookyaml.Table`, `authoryaml.Table` and
  `loanyaml.Table`, the schema each yaml adapter exports, joins and orders them in Go, and filters them with the
  `Match` of each specification, since a yaml file cannot filter.
- `LoadBooksSQLite(db)`, in `list_out_sqlite.go`, runs one query, `books LEFT JOIN authors LEFT JOIN loans` with a
  `WHERE` and an `ORDER BY`, written against the tables the `Schema` of each SQLite adapter creates.

Its test writes one library with the repositories of `book`, `author` and `loan` on each technology, and checks that
each outbound adapter keeps exactly the books the `Match` of both specifications keeps: they are the oracle, so a
`WHERE` that disagrees with them fails, and so does a change of a format or of a schema.

## Data of other domains

- The authors of the module `author`, to join the name of the author of each book: the `ID` and `Name` of
  `authoryaml.Table` in `LoadBooksYAML`, and the columns `id` and `name` of the table `authors` in `LoadBooksSQLite`.
- The loans of the module `loan`, to tell whether each book is lent: the `Book` and `Status` of `loanyaml.Table` in
  `LoadBooksYAML`, and the columns `book` and `status` of the table `loans` in `LoadBooksSQLite`.
