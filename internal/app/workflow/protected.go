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

// ProtectedGlobs returns the globs of the protected files, in file order; nil without them.
func (w Workflow) ProtectedGlobs() []string {
	var out []string
	for _, f := range w.ProtectedFiles {
		out = append(out, f.Glob)
	}
	return out
}

// Valid tells why the protected file is not valid: its glob is empty.
func (f ProtectedFile) Valid() error {
	if strings.TrimSpace(f.Glob) == "" {
		return errors.New("a path glob cannot be empty")
	}
	return nil
}
