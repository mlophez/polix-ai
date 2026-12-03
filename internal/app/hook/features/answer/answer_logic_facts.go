package answer

import (
	"fmt"
	"slices"

	"github.com/mlophez/polix-ai/internal/app/diff"
	"github.com/mlophez/polix-ai/internal/app/hook"
	"github.com/mlophez/polix-ai/internal/app/rule"
	"github.com/mlophez/polix-ai/internal/app/state"
	"github.com/mlophez/polix-ai/internal/app/workflow"
	"github.com/mlophez/polix-ai/internal/platform/glob"
)

// waiting reports whether the pass waits for a step.
func (r *pass) waiting() bool { return r.step != nil }

// ask makes s the step the pass waits for, unless it already waits for one or s is not valid.
func (r *pass) ask(s hook.Step, valid error) {
	if r.step == nil && valid == nil && !s.None() {
		r.step = &s
	}
}

// act returns the outcome of a step that acts, from the journal; when the journal has no more, the pass waits
// for s.
func (r *pass) act(s hook.Step, valid error) hook.Outcome {
	if r.waiting() {
		return hook.Outcome{}
	}
	if r.next < len(r.ev.Journal) {
		o := r.ev.Journal[r.next]
		r.next++
		return o
	}
	r.ask(s, valid)
	return hook.Outcome{}
}

// branch returns the current branch.
func (r *pass) branch() string {
	if r.ev.Facts.HasBranch {
		return r.ev.Facts.Branch
	}
	s := hook.Step{Branch: true}
	r.ask(s, s.Valid())
	return ""
}

// head returns the commit HEAD points to, learned with the branch: "" when unknown, as on a repository without
// commits.
func (r *pass) head() string {
	if r.ev.Facts.HasBranch {
		return r.ev.Facts.Head
	}
	s := hook.Step{Branch: true}
	r.ask(s, s.Valid())
	return ""
}

// refs returns what git moves without moving HEAD, the stash and an operation stopped halfway (hook.Facts.Refs).
func (r *pass) refs() string {
	if r.ev.Facts.HasRefs {
		return r.ev.Facts.Refs
	}
	s := hook.Step{Refs: true}
	r.ask(s, s.Valid())
	return ""
}

// hash returns the content hash of this epoch and whether it is known.
func (r *pass) hash() (string, bool) {
	if h, known, computed := r.ev.Facts.Hash(r.epoch); computed {
		return h, known
	}
	s := hook.Step{Hash: true, Epoch: r.epoch}
	r.ask(s, s.Valid())
	return "", false
}

// onCommit reports whether the event looks at the commit just made, not at the working tree: post_commit.
func (r *pass) onCommit() bool { return r.ev.Event.Name == workflow.PostCommit }

// commit returns the commit just made, the one HEAD points to, or why it cannot be read (then it is empty).
func (r *pass) commit() (hook.Commit, error) {
	if r.ev.Facts.HasCommit {
		return r.ev.Facts.Commit, r.ev.Facts.CommitErr
	}
	s := hook.Step{Commit: true}
	r.ask(s, s.Valid())
	return hook.Commit{}, nil
}

// unreadableCommit returns why the commit just made cannot be read, on post_commit, or "": a run over its files
// then fails instead of passing with none.
func (r *pass) unreadableCommit() string {
	if !r.onCommit() {
		return ""
	}
	if _, err := r.commit(); err != nil {
		return fmt.Sprintf("The commit cannot be read: %v", err)
	}
	return ""
}

// changed returns the files not committed yet, on post_commit those of the commit just made.
func (r *pass) changed() []string {
	if r.onCommit() {
		c, _ := r.commit()
		return c.Paths()
	}
	if r.ev.Facts.HasChanged {
		return r.ev.Facts.Changed
	}
	s := hook.Step{Changed: true}
	r.ask(s, s.Valid())
	return nil
}

// diff returns the size of the change of each file not committed yet, on post_commit that of the commit just made,
// and whether it could be measured.
func (r *pass) diff() (diff.Diff, bool) {
	if r.onCommit() {
		c, err := r.commit()
		return c.Diff, err == nil
	}
	if r.ev.Facts.HasDiff {
		return r.ev.Facts.Diff, r.ev.Facts.DiffErr == nil
	}
	s := hook.Step{Diff: true}
	r.ask(s, s.Valid())
	return diff.Diff{}, false
}

// exists reports whether a file of the working tree matching the patterns exists, ignored ones included.
func (r *pass) exists(patterns []string) bool {
	if r.waiting() || len(patterns) == 0 {
		return false
	}
	if exists, known := r.ev.Facts.Exists(patterns); known {
		return exists
	}
	s := hook.Step{Files: slices.Clone(patterns)}
	r.ask(s, s.Valid())
	return false
}

// rules returns the rules of the repository, or why they cannot be loaded.
func (r *pass) rules() ([]rule.Rule, error) {
	if r.ev.Facts.HasRules {
		return r.ev.Facts.Rules, r.ev.Facts.RulesErr
	}
	s := hook.Step{Rules: true}
	r.ask(s, s.Valid())
	return nil, nil
}

// currentState returns the log as this pass sees it, or why it cannot be read (then it is empty): the records of the
// file, the pending records of the earlier events of the call and the record this event is building, none of which is
// in the file yet (see flush). So a later entry or event of the call reads what an earlier one observed, as it did
// when each line was appended as soon as it was written.
func (r *pass) currentState() (state.State, error) {
	f := r.ev.Facts
	if !f.HasState {
		s := hook.Step{State: true}
		r.ask(s, s.Valid())
		return state.State{}, nil
	}
	if f.StateErr != nil {
		return state.State{}, f.StateErr
	}
	records := make([]state.Record, 0, len(f.State.Records)+len(f.Pending)+1)
	records = append(records, f.State.Records...)
	records = append(records, f.Pending...)
	if cur, err := r.recordOf(); err == nil && len(cur.Observations) > 0 {
		records = append(records, cur)
	}
	view := state.State{Records: records, Skipped: f.State.Skipped}
	return view, view.Valid()
}

// warnLog warns the user, once per pass, that the log cannot be read: the verbs that repeat by it act every time, and
// finished and finished_since_commit never hold.
func (r *pass) warnLog(err error) {
	w := fmt.Sprintf("polix cannot use its log (%v): run, inject, notify and the blocks with once act every time, and "+
		"finished and finished_since_commit do not hold", err)
	if !slices.Contains(r.warnings, w) {
		r.warnings = append(r.warnings, w)
	}
}

// ignored reports whether git ignores the path.
func (r *pass) ignored(p string) bool {
	if ignored, ok := r.ev.Facts.Ignored[p]; ok {
		return ignored
	}
	s := hook.Step{Ignored: p}
	r.ask(s, s.Valid())
	return false
}

// reals returns the real paths of the paths, asking for all those not known yet at once.
func (r *pass) reals(paths ...string) map[string]string {
	var missing []string
	for _, p := range paths {
		if _, ok := r.ev.Facts.Reals[p]; !ok && !slices.Contains(missing, p) {
			missing = append(missing, p)
		}
	}
	if len(missing) > 0 {
		s := hook.Step{Real: missing}
		r.ask(s, s.Valid())
		return nil
	}
	return r.ev.Facts.Reals
}

// symlink reports whether the entry at the absolute path is itself a symbolic link (see hook.Step.Link).
func (r *pass) symlink(path string) bool {
	if link, ok := r.ev.Facts.Links[path]; ok {
		return link
	}
	s := hook.Step{Link: path}
	r.ask(s, s.Valid())
	return false
}

// foreign reports whether the absolute folder dir is inside an existing git repository other than this one.
func (r *pass) foreign(dir string) bool {
	if foreign, ok := r.ev.Facts.Foreign[dir]; ok {
		return foreign
	}
	s := hook.Step{Foreign: dir}
	r.ask(s, s.Valid())
	return false
}

// missing returns the programs, of programs, that the PATH does not run. They are looked up once per call, so every
// call asks for the same programs: those of polix.yaml.
func (r *pass) missing(programs []string) []string {
	if r.ev.Facts.HasMissing {
		return r.ev.Facts.Missing
	}
	s := hook.Step{Programs: slices.Clone(programs)}
	r.ask(s, s.Valid())
	return nil
}

// unset returns the environment variables, of variables, that are not set. They are looked up once per call, so every
// call asks for the same variables: those of polix.yaml.
func (r *pass) unset(variables []string) []string {
	if r.ev.Facts.HasUnset {
		return r.ev.Facts.Unset
	}
	s := hook.Step{Variables: slices.Clone(variables)}
	r.ask(s, s.Valid())
	return nil
}

// contains reports whether a file matching the patterns holds want, at this epoch.
func (r *pass) contains(patterns []string, want string) bool {
	if r.waiting() {
		return false
	}
	if found, known := r.ev.Facts.Found(r.epoch, patterns, want); known {
		return found
	}
	s := hook.Step{Contains: patterns, Text: want, Epoch: r.epoch}
	r.ask(s, s.Valid())
	return false
}

// read returns the content of the file of this epoch and whether it can be read.
func (r *pass) read(p string) (string, bool) {
	if r.waiting() || p == "" {
		return "", false // an empty path names no file: it cannot be read
	}
	if data, readable, read := r.ev.Facts.Content(r.epoch, p); read {
		return data, readable
	}
	s := hook.Step{Read: p, Epoch: r.epoch}
	r.ask(s, s.Valid())
	return "", false
}

// treeDiff returns the paths that differ between the trees from and to, none when they are equal, those of them to
// no longer holds, removed, and why they could not be compared (a tree git no longer has, or git failing). It asks
// for the comparison it lacks.
func (r *pass) treeDiff(from, to string) (paths, removed []string, err error) {
	if from == to {
		return nil, nil, nil
	}
	paths, compared, err := r.ev.Facts.TreeDiff(from, to)
	if !compared {
		s := hook.Step{Compare: from, Tree: to}
		r.ask(s, s.Valid())
		return nil, nil, nil
	}
	return paths, r.ev.Facts.Removed(from, to), err
}

// sameScope reports whether the files in scope are the same in the trees from and to: the trees are equal, or no
// path that differs between them matches the globs of scope; with no scope, any differing path counts. It asks for
// the comparison it lacks, and returns why the trees could not be compared (a tree git no longer has, or git
// failing): they then count as different.
func (r *pass) sameScope(from, to string, scope []string) (bool, error) {
	if from == to {
		return true, nil
	}
	paths, compared, err := r.ev.Facts.TreeDiff(from, to)
	if !compared {
		s := hook.Step{Compare: from, Tree: to}
		r.ask(s, s.Valid())
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, p := range paths {
		if len(scope) == 0 || glob.AnyPath(scope, p) {
			return false, nil
		}
	}
	return true, nil
}
