package lend

import (
	"bytes"
	"context"
	"testing"
)

// The PortAdapter writes one line per book lent.
func TestNotifyWritesALine(t *testing.T) {
	lent, _ := available(t, "a", "ana").Lend(at)
	var w bytes.Buffer
	if err := NotifyLoan(&w)(context.Background(), lent); err != nil {
		t.Fatal(err)
	}
	if got := w.String(); got != "a lent at 2026-11-28T10:00:00Z\n" {
		t.Fatalf("wrote %q", got)
	}
}
