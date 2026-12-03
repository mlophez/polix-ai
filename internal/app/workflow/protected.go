package workflow

import (
	"errors"
	"strings"
)

// ProtectedFile is an item of guardrails.protected_files: a path glob no agent writes and the reason of its denials.
type ProtectedFile struct {
	Glob   string // the path glob, matched as the condition path
	Reason string // the reason of the denial, after the path; empty for the default advice
}

// DefaultProtectedReason is the reason of the denials of a protected file without one of its own, in English since
// polix writes it.
const DefaultProtectedReason = "only a person changes it."

// ProtectedFilesFrom is the origin of the entries guardrails.protected_files expands into (Entry.From).
const ProtectedFilesFrom = "guardrails." + ShortcutProtectedFiles

// ProtectedGlobs returns the globs of the protected files, in file order; nil without them.
func (w Workflow) ProtectedGlobs() []string {
	var out []string
	for _, f := range w.ProtectedFiles {
		out = append(out, f.Glob)
	}
	return out
}

// Advice returns what follows the protected path in a denial: the reason of the item, or the default one
// (DefaultProtectedReason).
func (f ProtectedFile) Advice() string {
	if f.Reason != "" {
		return f.Reason
	}
	return DefaultProtectedReason
}

// Valid tells why the protected file is not valid: its glob is empty.
func (f ProtectedFile) Valid() error {
	if strings.TrimSpace(f.Glob) == "" {
		return errors.New("a path glob cannot be empty")
	}
	return nil
}
