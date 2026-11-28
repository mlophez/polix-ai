package kit

import (
	"testing"
	"time"
)

func TestSystemTellsTheCurrentTimeAndLogs(t *testing.T) {
	k := System()
	before := time.Now()
	got := k.Now()
	if got.Before(before) || got.After(time.Now()) {
		t.Fatalf("got %v, not between %v and now", got, before)
	}
	if k.Log == nil {
		t.Fatal("no logger")
	}
}

func TestFixedTellsItsTime(t *testing.T) {
	at := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	k := Fixed(at)
	if !k.Now().Equal(at) || k.Log == nil {
		t.Fatalf("got %v, %v", k.Now(), k.Log)
	}
	k.Log.Info("discarded")
}
