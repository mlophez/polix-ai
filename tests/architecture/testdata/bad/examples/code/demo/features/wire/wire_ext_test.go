package wire_test

import (
	demowire "example.com/app/examples/code/demo/features/wire"
)

// TestExternal builds the Port from outside its package.
func TestExternal() {
	var load, notify any
	_ = demowire.Port{Load: load}
	_ = demowire.Port{Notify: notify, Load: load}
}
