# OpenLoan

Lends a book: it opens its loan. It is a command in the sense of CQRS: it loads the aggregate it changes, `loan.Loan`,
runs one operation on it and stores it whole, then calls what follows a loan. It belongs to the reference module
`examples/code/`, which polix does not ship.

## Trigger

```
lend <id>
```

- `<id>`: the id of the book, one word.

The composition root `examples/code/cmd/library` wires it: `loanopen.Command(loanopen.In{Store: loanopen.Store{Loans:
loans, Books: books, Authors: authors}, Kit: k, Port: loanopen.Port{Opened: notify.Run}})`, where `loans`, `books` and
`authors` are the repositories of one technology and `notify` the inbound port of NotifyLoan, the use case that follows
a loan.

## Injected

- Its own Store: `Store`, with only the repositories it uses (GOARCH-53). `Loans`, a `loan.Repository`, loads and
  saves the loan, the one aggregate it changes. `Books` and `Authors`, a `store.Getter` of each, read the book and its
  author: as Getters, the compiler keeps the command from saving them.
- The Kit of `examples/code/internal/platform/kit`: `Now`, the date of the loan, and `Log`.
- Its own Port: `Port`, with `Opened(ctx, l)`, what follows a loan. OpenLoan does not know what it is: the composition
  root wires there the `Run` of NotifyLoan, so neither imports the other. It has no out file.

## Inbound port and adapter

`Command` is the inbound adapter of the CLI. It parses the argument into a `book.ID`, runs `In.Run` and translates:

- success: prints `<id> lent`;
- `loan.ErrAlreadyOpen`: prints `<id> was already lent` and exits with 0;
- `book.ErrNotFound`: fails with `no book <id>`;
- `author.ErrNotFound`: fails with `book <id> has an author that does not exist`;
- `store.ErrConflict`: fails with `book <id> changed while it was being lent, 3 times: try again`;
- `book.ErrInvalidID`, `book.ErrOtherAuthor` and any other error: fail with it.

`In.Run(ctx, id)` knows no channel: it returns the open loan or a domain error. It runs on the skeleton
`store.Update`: its load gets the book, its author and its loan through the Store, its decide calls the logic `Open`
with `Kit.Now()`, and its save is `Store.Loans.Save`, which checks the version. When someone saved the loan meanwhile,
`store.Update` runs the three steps again, up to `store.Tries` times. Once the loan is saved, `Run` calls
`Port.Opened` with it; an error there is logged as a warning, `Run` returns no error, and nothing tries it again.

## Logic

`Open(l, b, a, at)` is a composition of functions of the domain, and nothing else (GOARCH-56): the policy
`book.WrittenBy(b, a)`, which fails with `book.ErrOtherAuthor` when `a` is not the author of `b`, then the operation
`l.Open(at)`, which returns the open loan, or `loan.ErrAlreadyOpen`.

## Data of other domains

- The module `book`, through `Store.Books`, a `store.Getter` of it: `Get` of the book, which must exist, for the
  policy `book.WrittenBy`.
- The module `author`, through `Store.Authors`, a `store.Getter` of it: `Get` of the author of the book, for the
  policy `book.WrittenBy`.
