// Package kit holds the Kit: the clock and the logger, which every use case may need from the technology and no use
// case owns, injected into its entry as one value. The entry asks it the date and passes it to the domain, which never reads the clock, and
// logs through it; the logic, pure, never sees it.
package kit

import (
	"io"
	"log/slog"
	"os"
	"time"
)

// Kit is the toolbox of a use case: each field is injectable, so cmd/polix wires the real ones with System and the
// tests pass their own. Every field is required (GOARCH-54): build it with System, or with all its fields in the tests.
// RULE: the Kit holds the clock and the logger, as injectable fields, and nothing else: a need of one use case is its
// RULE: Port, and a new field of the Kit needs a rule in ai/rules/ first.
// RULE: the Kit is injected into the entry, never into the logic: the entry asks the date and passes it to the domain.
// RULE: platform/kit never imports a domain.
type Kit struct {
	Now func() time.Time // the clock: the current time
	Log *slog.Logger     // the logger of the use case
}

// System returns the Kit of the machine: the clock of the system and a logger of text to stderr, at level Info.
func System() Kit {
	return Kit{Now: time.Now, Log: slog.New(slog.NewTextHandler(os.Stderr, nil))}
}

// Fixed returns a Kit for the tests: a clock that always tells at and a logger that discards everything.
func Fixed(at time.Time) Kit {
	return Kit{Now: func() time.Time { return at }, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
}
