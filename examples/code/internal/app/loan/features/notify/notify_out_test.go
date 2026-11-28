package notify

import (
	"bytes"
	"context"
	"testing"
)

func TestTellLoanWritesALine(t *testing.T) {
	var w bytes.Buffer
	if err := TellLoan(&w)(context.Background(), lent(t, "a")); err != nil ||
		w.String() != "a lent at 2026-11-28T10:00:00Z\n" {
		t.Fatalf("wrote %q, %v", w.String(), err)
	}
}
