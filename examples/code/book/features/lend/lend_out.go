package lend

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/mlophez/polix-ai/examples/code/book"
)

// NotifyLoan is the PortAdapter of Port.NotifyLoan: it returns the function that writes a line to w per book lent,
// "<id> lent at <date>", the date in RFC 3339. It uses no repository: the entry has those injected itself, and
// the output is only what the slice needs beyond them. Each field of Port has its own adapter function, so the
// wiring picks one per capability, never a whole object.
// RULE: the output gives one function per field of the Port, the PortAdapter, built with what it needs (w); it uses no
// RULE: repository.
func NotifyLoan(w io.Writer) func(context.Context, book.Book) error {
	return func(_ context.Context, b book.Book) error {
		_, err := fmt.Fprintf(w, "%s lent at %s\n", b.ID, b.LentAt.Format(time.RFC3339))
		return err
	}
}
