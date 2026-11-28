package close

import (
	"time"

	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
)

// Close is the logic of CloseLoan: a composition of functions of the domain, here one step, the operation
// Loan.Close, which returns the closed loan, loan.ErrNotOpen or loan.ErrCloseBeforeOpen (GOARCH-56). A new rule of
// returns, such as a fee for a late one, goes to the domain and is composed here.
func Close(l loan.Loan, at time.Time) (loan.Loan, error) {
	return l.Close(at)
}
