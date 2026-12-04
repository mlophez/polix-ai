package answer

import (
	"strings"

	"github.com/mlophez/polix-ai/internal/app/agent"
	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// warn carries out the verb warn of the entry e: it adds the expanded message to the contexts of ans, for the agent,
// and to its messages for the user, and logs a warn decision with it, every time the entry applies, with no state in
// the log. A message that expands to nothing is neither logged nor added.
func (r *pass) warn(e workflow.Entry, ans agent.Answer) agent.Answer {
	text := r.expand(e.Action.Warn.Message)
	if r.waiting() || strings.TrimSpace(text) == "" {
		return ans
	}
	r.log(workflow.VerbWarn, e.Line, "warn", text)
	return ans.Inform(text).Warn(text)
}
