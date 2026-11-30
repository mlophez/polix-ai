// Package diff is a change of a repository measured by its size: the lines and the files it touches. The measures
// are pure: they take the size of each change, and never read git themselves. How risky the change is, is the
// domain risk.
package diff

import (
	"errors"
	"fmt"
	"slices"

	"github.com/mlophez/polix-ai/internal/platform/glob"
)

// Diff is a change of the repository, one Change per file.
type Diff struct {
	Changes []Change
}

// Change is the size of the change of one file: its added and deleted lines, or Binary with both at zero.
type Change struct {
	Path    string // relative to the root of the repository, with forward slashes
	Added   int
	Deleted int
	Binary  bool
}

// Valid tells why a diff is not valid: an invalid change or a path repeated.
func (d Diff) Valid() error {
	seen := map[string]bool{}
	for _, c := range d.Changes {
		if err := c.Valid(); err != nil {
			return err
		}
		if seen[c.Path] {
			return fmt.Errorf("diff: path %q repeated", c.Path)
		}
		seen[c.Path] = true
	}
	return nil
}

// Valid tells why a change is not valid: no path, a negative count, or a binary change with lines.
func (c Change) Valid() error {
	switch {
	case c.Path == "":
		return errors.New("change: empty path")
	case c.Added < 0 || c.Deleted < 0:
		return fmt.Errorf("change %q: negative line count", c.Path)
	case c.Binary && (c.Added != 0 || c.Deleted != 0):
		return fmt.Errorf("change %q: a binary change counts no lines", c.Path)
	}
	return nil
}

// Narrow keeps the changes whose path matches any of the globs; no globs keep the whole diff.
func (d Diff) Narrow(patterns []string) Diff {
	out := d
	if len(patterns) == 0 {
		out.Changes = slices.Clone(d.Changes)
		return out
	}
	var kept []Change
	for _, c := range d.Changes {
		if glob.AnyPath(patterns, c.Path) {
			kept = append(kept, c)
		}
	}
	out.Changes = kept
	return out
}

// Lines sums the added and deleted lines of the changes.
func (d Diff) Lines() int {
	n := 0
	for _, c := range d.Changes {
		n += c.Lines()
	}
	return n
}

// Count returns how many files changed, deleted and binary included.
func (d Diff) Count() int {
	return len(d.Changes)
}

// Lines sums the added and deleted lines of the change.
func (c Change) Lines() int {
	return c.Added + c.Deleted
}
