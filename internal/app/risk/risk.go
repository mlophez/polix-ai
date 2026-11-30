// Package risk weighs a diff: the share of each file in the risk score, by where it lives, and the score itself.
// It is a judgment over the diff with the weights of the workflow; the diff only knows its sizes. The measures
// are pure: they take the diff and the weights as values, and never read git nor polix.yaml themselves.
package risk

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/mlophez/polix-ai/internal/app/diff"
	"github.com/mlophez/polix-ai/internal/app/workflow"
	"github.com/mlophez/polix-ai/internal/platform/glob"
)

// Risk is how a workflow weighs a change: the weights of risk.weights, the first whose glob matches a file giving
// its factor. Its zero value weighs every file DefaultFactor.
type Risk struct {
	Weights []workflow.Weight
}

// Contribution is the share of one file in the risk score: Factor times log2(1 + Lines).
type Contribution struct {
	Path   string
	Lines  int
	Factor float64
	Score  float64
}

// DefaultFactor is the weight of a file that no glob of the weights matches.
const DefaultFactor = 1.0

// Valid tells why a risk is not valid: a weight that is not valid (workflow.Weight.Valid).
func (r Risk) Valid() error {
	for _, w := range r.Weights {
		if err := w.Valid(); err != nil {
			return fmt.Errorf("risk: %w", err)
		}
	}
	return nil
}

// Valid tells why a contribution is not valid: no path, negative lines, or a negative or non-finite factor or score.
func (c Contribution) Valid() error {
	switch {
	case c.Path == "":
		return errors.New("contribution: empty path")
	case c.Lines < 0:
		return fmt.Errorf("contribution %q: negative line count", c.Path)
	case math.IsNaN(c.Factor) || math.IsInf(c.Factor, 0) || c.Factor < 0:
		return fmt.Errorf("contribution %q: invalid factor", c.Path)
	case math.IsNaN(c.Score) || math.IsInf(c.Score, 0) || c.Score < 0:
		return fmt.Errorf("contribution %q: invalid score", c.Path)
	}
	return nil
}

// Contributions returns the share of each change of d in the risk score, the highest first, then by path. The
// factor of a change is that of the first weight whose glob matches it, else DefaultFactor. An invalid weight, which
// polix config check reports, is skipped, and so is an invalid change, which diff.Diff.Valid rejects.
func (r Risk) Contributions(d diff.Diff) []Contribution {
	out := make([]Contribution, 0, len(d.Changes))
	for _, c := range d.Changes {
		factor := DefaultFactor
		for _, w := range r.Weights {
			if w.Valid() == nil && glob.Path(w.Glob, c.Path) {
				factor = w.Factor
				break
			}
		}
		lines := c.Lines()
		ct := Contribution{
			Path:   c.Path,
			Lines:  lines,
			Factor: factor,
			Score:  factor * math.Log2(1+float64(lines)),
		}
		if err := ct.Valid(); err != nil {
			continue
		}
		out = append(out, ct)
	}
	slices.SortFunc(out, func(a, b Contribution) int {
		if a.Score != b.Score {
			if a.Score > b.Score {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Path, b.Path)
	})
	return out
}

// Score is the risk score of d: the sum of the scores of its contributions, rounded half away from zero.
func (r Risk) Score(d diff.Diff) int {
	sum := 0.0
	for _, c := range r.Contributions(d) {
		sum += c.Score
	}
	return int(math.Round(sum))
}
