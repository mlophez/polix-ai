package notify

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/kit"
)

// at is the time of the loans of the tests.
var at = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

// lent is the loan of the book id, open at at, or the test fails.
func lent(t *testing.T, id string) loan.Loan {
	t.Helper()
	b, err := book.NewID(id)
	if err != nil {
		t.Fatal(err)
	}
	l, err := loan.RehydrateLoan(b, loan.Closed, time.Time{}, time.Time{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if l, err = l.Open(at); err != nil {
		t.Fatal(err)
	}
	return l
}

// Run tells the open loan through the Port, and returns the error of the Port as it is.
func TestRunTellsTheLoan(t *testing.T) {
	var told []loan.Loan
	in := In{Kit: kit.Fixed(at), Port: Port{TellLoan: func(_ context.Context, l loan.Loan) error {
		told = append(told, l)
		return nil
	}}}
	if err := in.Run(context.Background(), lent(t, "a")); err != nil || len(told) != 1 || told[0].Book.String() != "a" {
		t.Fatalf("told %+v, %v", told, err)
	}
	boom := errors.New("boom")
	in.Port = Port{TellLoan: func(context.Context, loan.Loan) error { return boom }}
	if err := in.Run(context.Background(), lent(t, "a")); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
}
