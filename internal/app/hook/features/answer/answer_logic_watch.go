package answer

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/mlophez/polix-ai/internal/app/agent"
	"github.com/mlophez/polix-ai/internal/app/state"
	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// maxCommandEdits is how many paths a command may change and still have each evaluated as an edit; past it the
// session would be flooded, so only the blocks of pre_edit are evaluated and the agent gets the count.
const maxCommandEdits = 25

// watches reports whether the workflow applies something to an edit, guardrails.protected_files or an entry on
// pre_edit or post_edit (format_on_edit already expanded into one), so the files a command changes are worth
// finding: only then does a command cost the content hash before and after it.
func watches(wf workflow.Workflow) bool {
	return len(wf.ProtectedFiles) > 0 || len(wf.On[workflow.PreEdit]) > 0 || len(wf.On[workflow.PostEdit]) > 0
}

// commandKey is the key that pairs the snapshot of a command with its post_command: the id the agent gives the call
// of the tool, the same before and after it, else the command line.
func commandKey(ev agent.Event) string {
	if ev.ToolUse != "" {
		return ev.ToolUse
	}
	return ev.Command
}

// snapshot records the content right before a command runs, on the last event before it of the call (see
// lastBefore), when the valid workflow watches and nothing blocked the line: an observed `snapshot` line with the
// content hash of the epoch the entries left, the HEAD commit, the refs git moves without HEAD (hook.Facts.Refs)
// and the key of the command. An unknown hash writes none, with the warning of the call.
func (r *pass) snapshot() {
	key := commandKey(r.ev.Event)
	if key == "" || !watches(r.guardrails()) {
		return
	}
	hash, known := r.hash()
	refs := r.refs()
	if r.waiting() || !known {
		return
	}
	_ = r.noteWith(0, state.OutcomeSnapshot, key, hash, refs, "")
}

// watch finds the files the command of a post_command changed, when the valid workflow watches and the post_command
// was not watched already (agent.Event.Watched): the latest `snapshot` line of the session, the actor and the key of
// the command is compared with the current content, unless a `watched` line of the same key came after it. Any
// post_command that finds it writes that `watched` line, so a snapshot is compared once: a later post_command of the
// same key without a snapshot of its own (a pre_command that did not reach polix) finds none. When HEAD, the stash or
// an operation stopped halfway moved since the snapshot (a pull, a checkout, a commit, a git stash, a merge stopped on
// its conflicts) the changes are git's: nothing is done, and the skip is logged as builtin. The paths the command
// changed become the edits the shell evaluates next in the same call, before the entries of the post_command (see
// derive and command). Without a snapshot, with an unknown hash or with a log that cannot be read nothing happens;
// two trees that cannot be compared warn the user.
func (r *pass) watch() agent.Answer {
	ev := r.ev.Event
	key := commandKey(ev)
	if key == "" || ev.Watched || !watches(r.guardrails()) {
		return agent.Answer{}
	}
	st, err := r.currentState()
	if r.waiting() || err != nil {
		return agent.Answer{}
	}
	q := state.Query{Outcome: state.OutcomeSnapshot, Session: ev.Session, Actor: ev.Actor, Key: key}
	consumed := state.Query{Outcome: state.OutcomeWatched, Session: ev.Session, Actor: ev.Actor, Key: key}
	if q.Valid() != nil || consumed.Valid() != nil {
		return agent.Answer{}
	}
	snap, found := st.Latest(q)
	if !found || st.Index(consumed) > snap.Seq || snap.Hash == "" {
		return agent.Answer{}
	}
	_ = r.note(0, state.OutcomeWatched, key, "")
	head, refs := r.head(), r.refs()
	if r.waiting() {
		return agent.Answer{}
	}
	if moved := gitMoved(snap, head, refs); moved != "" {
		r.log(builtinProtection, 0, "skip", moved+" while the command ran: its changes are git's, polix does not "+
			"check them")
		return agent.Answer{}
	}
	paths, removed := r.commandChanges(snap.Hash)
	if r.waiting() {
		return agent.Answer{}
	}
	return r.derive(snap.Hash, paths, removed)
}

// gitMoved says what git moved since the snapshot snap, given the current HEAD commit and the refs git moves
// without HEAD (the stash and an operation stopped halfway, see hook.Facts.Refs): "" when neither moved.
func gitMoved(snap state.Match, head, refs string) string {
	switch {
	case head != snap.Record.Head:
		return fmt.Sprintf("HEAD moved from %q to %q", snap.Record.Head, head)
	case refs != snap.Refs:
		return fmt.Sprintf("the stash or the operation of git in progress went from %q to %q", snap.Refs, refs)
	}
	return ""
}

// commandChanges returns the paths that differ between the tree of the snapshot and the current content, and those
// of them the current content no longer holds: none with an unknown hash, and none with a warning for the user when
// the trees cannot be compared.
func (r *pass) commandChanges(snapshot string) (paths, removed []string) {
	hash, known := r.hash()
	if r.waiting() || !known {
		return nil, nil
	}
	paths, removed, err := r.treeDiff(snapshot, hash)
	if r.waiting() {
		return nil, nil
	}
	if err != nil {
		r.warnings = append(r.warnings, fmt.Sprintf(
			"polix cannot compare the content before and after the command (%v): it did not check the files it changed",
			err))
		return nil, nil
	}
	return paths, removed
}

// derive turns the paths a command changed, removed ones included, into the edits the shell evaluates next in the
// same call, in order: a pre_edit of each path, those the command removed last (on a file system that folds case, a
// path renamed only in case is then removed before its own name is written back), then a post_edit of each path
// that still exists, and at last the post_command itself, watched (agent.Event.Watched), so its entries come after
// the edits. Each is made by the command (agent.Event.ByCommand) in the session, by the actor, with its agent id, and
// the agent of the post_command, located inside the root; a pre_edit carries the tree snapshot, where a block puts
// its path back from (see restoreBlock). Past maxCommandEdits paths, as after an install or a generator, only the
// pre_edit follow, flagged so only their blocks are evaluated, and the agent gets the count as context, logged as an
// inform of builtin. Without paths nothing follows, and the entries of the post_command are evaluated at once.
func (r *pass) derive(snapshot string, paths, removed []string) agent.Answer {
	if len(paths) == 0 {
		return agent.Answer{}
	}
	var ans agent.Answer
	over := len(paths) > maxCommandEdits
	if over {
		text := fmt.Sprintf("A command changed %d files, more than %d: polix did not evaluate them as edits, so the "+
			"entries of %s and %s did not apply to them, but for the blocks of %s.", len(paths), maxCommandEdits,
			workflow.PreEdit, workflow.PostEdit, workflow.PreEdit)
		r.log(builtinProtection, 0, "inform", text)
		ans = ans.Inform(text)
	}
	order := slices.Clone(paths)
	slices.SortStableFunc(order, func(a, b string) int {
		return boolOrder(slices.Contains(removed, a), slices.Contains(removed, b))
	})
	var post []agent.Event
	for _, p := range order {
		gone := slices.Contains(removed, p)
		if e, ok := r.derived(workflow.PreEdit, p, snapshot, gone, over); ok {
			r.follow = append(r.follow, e)
		}
		if e, ok := r.derived(workflow.PostEdit, p, "", false, false); ok && !gone && !over {
			post = append(post, e)
		}
	}
	r.follow = append(append(r.follow, post...), r.ev.Event.Watch())
	return ans
}

// derived returns the edit name of the path p made by the command (agent.Event.ByCommand), in the session, by the
// actor, with its agent id, and the agent of the post_command, located inside the root, and whether it is valid. A
// pre_edit carries the tree snapshot, whether the command removed the path, whether only its blocks are
// evaluated, the epoch of the content the command left and the key of the command.
func (r *pass) derived(name, p, snapshot string, removed, blocksOnly bool) (agent.Event, bool) {
	ev := r.ev.Event
	left, key := 0, ""
	if name == workflow.PreEdit {
		left, key = r.epoch, commandKey(ev)
	}
	e := agent.Event{Name: name, Agent: ev.Agent, Session: ev.Session, Actor: ev.Actor, AgentID: ev.AgentID,
		Cwd: ev.Cwd, AbsPath: absolute(r.ev.Root, "", filepath.FromSlash(p)), ByCommand: true, Snapshot: snapshot,
		Removed: removed, BlocksOnly: blocksOnly, Left: left, CommandKey: key}
	e = e.Locate(p, true)
	return e, e.Valid() == nil
}

// boolOrder orders false before true.
func boolOrder(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}
