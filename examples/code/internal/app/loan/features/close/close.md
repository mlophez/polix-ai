# CloseLoan

Returns a lent book to the library: it closes its loan. It is a command in the sense of CQRS that changes one
aggregate, `loan.Loan`. It belongs to the reference module `examples/code/`, which polix does not ship.

## Trigger

```
return <id>
```

- `<id>`: the id of the book, one word.

The composition root `examples/code/cmd/library` wires it: `loanclose.Command(loanclose.In{Store:
loanclose.Store{Loans: loans}, Kit: k})`, where `loans` is the repository of loans of one technology.

## Injected

- Its own Store: `Store`, with only `Loans`, the `loan.Repository`: it reads nothing else.
- The Kit of `examples/code/internal/platform/kit`: `Now`, the date of the return, and `Log`.
- No Port: nothing follows a return yet.

## Inbound port and adapter

`Command` parses the argument into a `book.ID`, runs `In.Run` and translates: success prints `<id> returned`;
`loan.ErrNotOpen` prints `<id> was not lent` and exits with 0; `store.ErrConflict` fails with `book <id> changed while
it was being returned, 3 times: try again`; any other error fails with it. A book that does not exist has a closed
loan, so it is told as not lent.

`In.Run(ctx, id)` runs on `store.Update`: its load is `Store.Loans.Get`, its decide the logic `Close` with
`Kit.Now()`, and its save `Store.Loans.Save`, which checks the version.

## Logic

`Close(l, at)` is a composition of one function of the domain, the operation `Loan.Close`, which fails with
`loan.ErrNotOpen` or `loan.ErrCloseBeforeOpen` (GOARCH-56).

## Data of other domains

None: it reads only the loans, the aggregate of its own domain.
