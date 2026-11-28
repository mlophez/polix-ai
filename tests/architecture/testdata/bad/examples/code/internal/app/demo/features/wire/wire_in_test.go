package wire

import (
	"testing"

	"example.com/app/examples/code/internal/platform/kit"
)

// TestWire builds the wiring, whole and with gaps.
func TestWire(t *testing.T) {
	var demos, others, notify, load, now, log, s, p any
	_ = In{Store: Store{Demos: demos, Others: others}, Kit: kit.Kit{Now: now, Log: log}, Port: Port{Notify: notify, Load: load}}
	_ = Port{notify, load}
	_ = Port{Notify: notify}
	_ = Port{Notify: nil, Load: load}
	_ = In{Store: s, Port: p}
	_ = Store{}
	_ = kit.Kit{Now: now}
	_ = Port{notify, nil}
}
