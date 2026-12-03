package answer

import (
	"path/filepath"

	"github.com/mlophez/polix-ai/internal/app/agent"
	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// edit answers pre_edit and post_edit, an edit about to happen and one that happened. Before an edit come its
// protections (see protectEdit), but for an edit a command made: the state of polix lives in the git directory,
// which no tree holds. A post_edit a command made is skipped when the call is blocked: a pre_edit of the command was
// refused (see restoreBlock), and so is one of a path that is a symbolic link (see link). An unusable workflow fails
// closed before an edit, but for what fixing it needs (see unusableEdit), and only warns after one. Without
// polix.yaml nothing else happens, and neither for an edit outside the repository. A failing run after
// an edit reaches the AI as context (workflow.Informed), and so does a failing run on an edit a command made, while
// its block puts the path back and refuses the command (see apply).
func (r *pass) edit() agent.Answer {
	pre := r.ev.Event.Name == workflow.PreEdit
	if r.byCommand && !pre && r.ev.Facts.Blocked {
		return agent.Answer{}
	}
	if pre && !r.byCommand {
		if ans, denied := r.protectEdit(); r.waiting() || denied {
			return ans
		}
	}
	if r.ev.Invalid != nil {
		if pre {
			return r.unusableEdit()
		}
		return r.warnUnusable()
	}
	if !r.ev.Present || r.ev.Event.Outside {
		return agent.Answer{}
	}
	if r.linked(pre) {
		return agent.Answer{}
	}
	return r.evaluate(agent.Answer{})
}

// linked reports, for a post_edit a command made, whether its path is a symbolic link (see link), or the pass waits
// for the fact.
func (r *pass) linked(pre bool) bool {
	return r.byCommand && !pre && (r.link() || r.waiting())
}

// link reports whether the path of the edit is a symbolic link: what a command changed is the link, and a run of
// post_edit, a formatter, writes through it to its target, which may lie outside the repository. The path is a link
// when its real path is not its folder's real path with its own name.
func (r *pass) link() bool {
	abs := absolute(r.ev.Root, "", r.ev.Event.AbsPath)
	if abs == "" {
		return false
	}
	dir := filepath.Dir(abs)
	reals := r.reals(abs, dir)
	if r.waiting() {
		return false
	}
	return reals[abs] != filepath.Join(reals[dir], filepath.Base(abs))
}

// protectEdit applies the protections of an edit, which come before the entries of the workflow and before the skip
// of the edits outside the repository, and reports whether one denied it, logged as builtin: nobody edits the state of
// polix, whatever the workflow says, also without one or with an invalid one, its folder and the path compared by
// their real paths. The paths of guardrails.protected_files are the first entries of pre_edit (see
// workflow.Guardrails.Expand), which no actor skips, also for a file git ignores.
func (r *pass) protectEdit() (agent.Answer, bool) {
	ev, fold := r.ev.Event, r.ev.Fold()
	if abs := absolute(r.ev.Root, "", ev.AbsPath); abs != "" {
		reals := r.reals(r.ev.StateDir(), abs)
		if r.waiting() {
			return agent.Answer{}, false
		}
		if within(reals[r.ev.StateDir()], reals[abs], fold) {
			return r.deny(builtinProtection, 0, reasonStateEdit)
		}
	}
	return agent.Answer{}, false
}

// unusableEdit answers an edit about to happen with a workflow that cannot be used: an edit outside the repository or
// of a file git ignores goes through (see skippedUnusable), and the main session may edit the workflow to fix it,
// unless it requires a newer polix, so the agent does not take options out of it to please an old binary. Any other
// edit is refused.
func (r *pass) unusableEdit() agent.Answer {
	ev := r.ev.Event
	_, _, tooOld := r.unusable()
	skipped := r.skippedUnusable()
	if r.waiting() || skipped || (!tooOld && ev.Actor == agent.ActorSession && ev.Path == workflow.File) {
		return agent.Answer{}
	}
	return r.refuseUnusable()
}

// skippedUnusable reports an edit that an unusable workflow never refuses: one outside the repository (scratchpad,
// memory, another repository) or of a file git ignores. Only that refusal skips ignored files; the entries of a
// usable workflow apply to them.
func (r *pass) skippedUnusable() bool {
	ev := r.ev.Event
	return ev.Outside || r.ignored(ev.Path)
}
