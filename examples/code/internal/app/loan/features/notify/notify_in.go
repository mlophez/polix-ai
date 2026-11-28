// Package notify is the use case NotifyLoan of the reference module: it tells that a book was lent. It is no command
// of the CLI: the composition root runs it after OpenLoan, through the Port of OpenLoan, with the open loan. It never
// imports OpenLoan, nor OpenLoan it, so a use case composes with another without knowing it. It has no logic: it
// decides nothing, it only tells; the text of the notice is the format of its channel, which its out file gives.
package notify

import (
	"context"

	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/kit"
)

// Port is what NotifyLoan needs from outside its slice, as injectable functions: one field per capability, named
// for what the business asks. The out files give each function. Every field is required (GOARCH-54).
type Port struct {
	TellLoan func(ctx context.Context, l loan.Loan) error // tells that the loan l opened
}

// In is the inbound port of NotifyLoan: the Kit and its Port, and no Store, since it reads nothing stored: the lent
// book brings what it needs. Every field is required (GOARCH-54).
type In struct {
	Kit  kit.Kit // shared by every use case: the logger
	Port Port    // its own: tells the notice
}

// Run tells that the loan l opened through the Port and logs it. An error of the Port returns as it is, for
// whoever runs it to decide.
// RULE: a use case that follows another takes the domain value the first returned, never its In nor its Store.
func (in In) Run(ctx context.Context, l loan.Loan) error {
	if err := in.Port.TellLoan(ctx, l); err != nil {
		return err
	}
	in.Kit.Log.DebugContext(ctx, "loan told", "book", l.Book)
	return nil
}
