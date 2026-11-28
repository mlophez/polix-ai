# NotifyLoan

Tells that a book was lent. No command of the CLI runs it: it follows OpenLoan. It belongs to the reference module
`examples/code/`, which polix does not ship.

## Trigger

A loan that OpenLoan saved. The composition root (`examples/code/cmd/library`) wires `In.Run` into `Port.Opened` of
OpenLoan, which calls it with the open loan once saved. NotifyLoan never imports OpenLoan, nor OpenLoan it: only the
composition root knows that the one follows the other.

## Injected

- No Store: the open loan brings what it needs.
- The Kit of `examples/code/internal/platform/kit`, of which it uses `Log`.
- Its own Port: `Port`, with `TellLoan`, which the out files give.

## Inbound port and adapter

`In.Run(ctx, l)` tells the loan `l` through `Port.TellLoan` and logs it at level Debug. An error of the Port returns as
it is: OpenLoan logs it as a warning and the loan stands, so a notice that fails is not told again.

## Logic

None: NotifyLoan decides nothing, it only tells.

## Outbound adapters

`Port.TellLoan(ctx, l)` tells that the loan `l` opened. The out file gives `TellLoan(w)`, which writes the notice to
`w`, one per line: `<book> lent at <date>`, the date in RFC 3339. The text is the format of this channel, so it lives
in the out file.

## Data of other domains

None: it reads no storage, only the loan it is given.
