package list

import (
	"strings"

	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
)

// line renders the view v for the CLI: [x] when lent and [ ] when in the library, its id, the name of its author when
// known, and its tags between parentheses when it has any. It is the format of the channel, not a rule of the
// business: it belongs to the out files, never to the logic nor the domain.
// RULE: the format of a channel lives in the out files, never in the logic nor the domain.
func line(v View) string {
	mark := "[ ]"
	if v.Status == loan.Open {
		mark = "[x]"
	}
	s := mark + " " + v.ID.String()
	if v.Author != "" {
		s += " by " + v.Author
	}
	if len(v.Tags) > 0 {
		tags := make([]string, len(v.Tags))
		for i, t := range v.Tags {
			tags[i] = t.String()
		}
		s += " (" + strings.Join(tags, ", ") + ")"
	}
	return s
}
