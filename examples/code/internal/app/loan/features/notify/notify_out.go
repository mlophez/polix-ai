package notify

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
)

// TellLoan is the outbound adapter of Port.TellLoan: it returns the function that writes the notice of each loan to w,
// one per line, "<id> lent at <date>" with the date in RFC 3339. The text is the format of this channel.
// RULE: the out files give one function per field of the Port, the outbound adapter, built with what it needs (w).
// RULE: the format of a channel lives in its adapter, never in the logic nor the domain.
func TellLoan(w io.Writer) func(context.Context, loan.Loan) error {
	return func(_ context.Context, l loan.Loan) error {
		_, err := fmt.Fprintf(w, "%s lent at %s\n", l.Book, l.OpenedAt.Format(time.RFC3339))
		return err
	}
}
