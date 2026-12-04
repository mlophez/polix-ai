package answer

import (
	"slices"
	"strings"

	"github.com/mlophez/polix-ai/internal/app/agent"
	"github.com/mlophez/polix-ai/internal/app/state"
	"github.com/mlophez/polix-ai/internal/app/workflow"
)

const (
	// actionRequirements is the action of the decisions about requirements in the log.
	actionRequirements = "requirements"
	// keyRequirements starts the key of the context of the missing programs, followed by their names.
	keyRequirements = actionRequirements + ": "
)

// session answers start, prompt, skill and subagent_start: the start of a session (or the compaction of its
// context), a prompt of the user, the start of a skill and the start of a subagent. They come with no protection, and
// an unusable workflow only warns. Without polix.yaml nothing happens.
//
// On start the start context of the workflow, always injected, comes before the entries, so the contexts of the
// repository have the last word. On start and subagent_start, which begin a new context, and on skill, whose
// instructions come each time it starts, every inject injects each time it applies. On start and subagent_start,
// with the answer known, they write that the session, keyed by the source of the start, or the subagent of the type
// of the actor, with its id, started when the workflow observes it (workflow.Workflow.ObservesStart), so its
// once-only injects are due again (see due) and the subagents still running are known (see agentsRunning).
// On skill, with the answer known and not a block, it writes that the skill started, keyed by its name, for the
// condition started. subagent_start and skill get neither the start context nor the requirements, which are told to the main session on
// a prompt, and a block on skill refuses the skill. On prompt a refusal rejects the prompt, so its contexts never
// reach the AI: its once-only injects are written as injected only when the answer does not refuse. On prompt, before the entries, the programs of requirements the PATH does not run
// are told to the AI once (see requirements).
func (r *pass) session() agent.Answer {
	if r.ev.Invalid != nil {
		return r.warnUnusable()
	}
	if !r.ev.Present {
		return agent.Answer{}
	}
	name := r.ev.Event.Name
	start := name == workflow.Start || name == workflow.SubagentStart
	// A skill brings its instructions each time it starts, so its injects act every time, as on a start.
	always := start || name == workflow.Skill
	var ans agent.Answer
	switch name {
	case workflow.Start:
		ans = r.guidance(ans)
	case workflow.Prompt:
		ans = r.requirements(ans)
		if r.waiting() {
			return ans
		}
	}
	r.always = always
	ans = r.entries(ans)
	if r.waiting() {
		return ans
	}
	if !ans.Block {
		r.writeInjected()
	} else {
		r.unreached()
	}
	if r.waiting() {
		return ans
	}
	r.observeStart(start, ans)
	if r.waiting() {
		return ans
	}
	return r.callWarnings(ans)
}

// observeStart notes that the session or the subagent started, when start and the workflow observes it, and that the
// skill started when the event is skill and its call does not block (neither ans nor an earlier event of the call), keyed by the name as it came, so the
// condition started can read it on any later event whether or not an entry acted on this one.
func (r *pass) observeStart(start bool, ans agent.Answer) {
	if start && r.ev.Workflow.ObservesStart() {
		_ = r.note(0, state.OutcomeStarted, r.ev.Event.Source, "")
	}
	if r.ev.Event.Name == workflow.Skill && !ans.Block && !r.ev.Facts.Blocked {
		_ = r.note(0, state.OutcomeStarted, r.ev.Event.Skill, "")
	}
}

// requirements adds to ans the context of the requirements the session lacks: the programs, git included
// (workflow.Programs), the PATH does not run and the environment variables not set, undefined or empty. It is one
// once-only inject of the session: at line 0, keyed by keyRequirements and the missing names, the programs first, so
// it is due again after a start of the session or when the set of missing names changes. With only programs missing,
// its text and its key are those of the programs alone. It is skipped, and the skip logged, while not due; it is kept
// to be written as injected (see writeInjected), and it never blocks. Without requirements it looks nothing up, and it
// never reads the value of a variable beyond whether it is set.
func (r *pass) requirements(ans agent.Answer) agent.Answer {
	w := r.ev.Workflow
	if len(w.Requirements) == 0 && len(w.Variables) == 0 {
		return ans
	}
	var missing, unset []string
	if len(w.Requirements) > 0 {
		missing = r.missing(w.Programs())
	}
	if !r.waiting() && len(w.Variables) > 0 {
		unset = r.unset(w.Variables)
	}
	if r.waiting() || len(missing)+len(unset) == 0 {
		return ans
	}
	names := strings.Join(append(slices.Clone(missing), unset...), ", ")
	key := keyRequirements + names
	due := r.due(0, key)
	if r.waiting() {
		return ans
	}
	if !due {
		what := "programs"
		if len(unset) > 0 {
			what = "requirements"
		}
		r.log(actionRequirements, 0, "skip", "the missing "+what+" "+names+
			" were already told to "+r.ev.Event.Actor+" in this session")
		return ans
	}
	r.injected = append(r.injected, passInject{line: 0, key: key})
	return ans.Inform(requirementsText(missing, unset))
}

// requirementsText is the context of the missing programs and the unset variables: a sentence for each kind that
// lacks something, then what the AI does about them. With only programs missing, it is the text of the programs alone.
func requirementsText(missing, unset []string) string {
	var text string
	if len(missing) > 0 {
		text = "These programs that polix.yaml requires are not on the PATH: " + strings.Join(missing, ", ") + ". "
	}
	if len(unset) == 0 {
		return text + "Before doing anything else, tell the user which ones are missing and propose the commands " +
			"that would install them; install nothing without the user's approval."
	}
	return text + "These environment variables that polix.yaml requires are not set: " + strings.Join(unset, ", ") +
		". Before doing anything else, tell the user which ones are missing and propose how to install or set them; " +
		"install or set nothing without the user's approval."
}

// guidance adds to ans the start context of the workflow (workflow.Workflow.SessionContext), rendered with the root
// of the working tree of the event: the rules on staging and commits, the root and the folders of the AI below path.
// It is always injected on start; only a template that failed to render would leave it empty.
func (r *pass) guidance(ans agent.Answer) agent.Answer {
	if text := r.ev.Workflow.SessionContext(r.ev.Root); text != "" {
		return ans.Inform(text)
	}
	return ans
}
