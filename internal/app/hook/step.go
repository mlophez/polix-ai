package hook

import (
	"errors"
	"time"

	"github.com/mlophez/polix-ai/internal/app/rule"
	"github.com/mlophez/polix-ai/internal/app/state"
)

// Step is what the evaluation of an event needs from the outside before it can go on: read one fact of the
// repository, run a command or the check of a rule, put files back, or append a record to the log. The zero Step is
// none: the answer is ready. Exactly one of its fields asks; Epoch goes with Hash and Read, Tree with Compare, Source
// with Restore.
type Step struct {
	Compare  string   // the paths that differ between this tree, of an observation, and Tree
	Tree     string   // the tree of the current content, at the epoch of the evaluation
	Branch   bool     // the current branch and the HEAD commit
	Refs     bool     // what git moves without moving HEAD: the stash and an operation stopped halfway
	Hash     bool     // the content hash, at Epoch
	Epoch    int      // the runs carried out before the fact of Hash or Read, which a run may change
	Changed  bool     // the files not committed yet
	Diff     bool     // the size of the change of each file not committed yet
	Commit   bool     // the commit HEAD points to: the size of its change, its short hash and its subject
	Files    []string // whether a file of the working tree matching these patterns exists, ignored ones and the git folder included
	Rules    bool     // the rules of the folder of rules, rules/ below path (ai/rules/ by default)
	State    bool     // the log of polix
	Ignored  string   // whether git ignores this path, relative to the root
	Real     []string // the real paths of these absolute paths, symlinks resolved
	Foreign  string   // whether this absolute folder is inside an existing git repository other than this one
	Link     string   // whether the entry at this absolute path is itself a symbolic link, whatever it points to
	Programs []string // which of these programs are not on the PATH
	// Variables asks which of these environment variables are not set, undefined or empty; never their values.
	Variables []string
	Contains  []string // whether a file matching these patterns holds Text, at Epoch
	Text      string
	Read      string        // the content of this file, relative to the root with slashes, at Epoch
	Run       []string      // run this command from the root
	Check     *rule.Run     // run this invocation of the checks of one or several rules from the root
	Append    *state.Record // append this record to the log, one line
	// Restore puts these paths, relative to the root with slashes, back in the working tree as Source holds them,
	// removing those it does not hold.
	Restore []string
	Source  string // the tree Restore takes the paths from
}

// Outcome is the result of a step that acts (Run, Check, Restore or Append): what it printed and why it failed, nil
// when it did not, and, for a Run or a Check, how long it took, which the shell measures (the logic never reads the
// clock).
type Outcome struct {
	Output string
	Err    error
	Took   time.Duration
}

// Valid tells why the step is not one step: it asks for several things at once, or a negative epoch.
func (s Step) Valid() error {
	switch {
	case s.asks() > 1:
		return errors.New("a step asks for one thing at a time")
	case s.Epoch < 0:
		return errors.New("the epoch of a step cannot be negative")
	case s.Contains != nil && s.Text == "":
		return errors.New("a search needs its text")
	case (s.Compare == "") != (s.Tree == ""):
		return errors.New("a comparison needs both trees")
	case (s.Restore != nil || s.Source != "") && (len(s.Restore) == 0 || s.Source == ""):
		return errors.New("a restore needs its paths and the tree they come from")
	case s.Run != nil && len(s.Run) == 0:
		return errors.New("a run needs a command")
	case s.Programs != nil && len(s.Programs) == 0, s.Variables != nil && len(s.Variables) == 0:
		return errors.New("a lookup needs its names")
	}
	return nil
}

// None reports whether the step asks for nothing: the answer is ready.
func (s Step) None() bool { return s.asks() == 0 }

// asks counts the things the step asks for: one for a step, none when the answer is ready.
func (s Step) asks() int {
	n := 0
	for _, asks := range []bool{s.Branch, s.Refs, s.Hash, s.Changed, s.Diff, s.Commit, s.Files != nil, s.Rules, s.State, s.Ignored != "",
		s.Real != nil, s.Foreign != "", s.Link != "", s.Programs != nil, s.Variables != nil, s.Contains != nil, s.Read != "", s.Run != nil,
		s.Check != nil, s.Append != nil, s.Compare != "", s.Restore != nil} {
		if asks {
			n++
		}
	}
	return n
}

// Timed returns the evaluation with the time the step that acted last took, the one Note just noted: the shell
// measures a Run and a Check, and the logic records it as the duration of the action. Without an outcome in the journal
// it returns the evaluation as it is. The journal is a copy of its own (see Note), so the evaluation the shell passed in
// stays as it was.
func (e Evaluation) Timed(took time.Duration) Evaluation {
	n := len(e.Journal)
	if n == 0 {
		return e
	}
	o := Outcome{Output: e.Journal[n-1].Output, Err: e.Journal[n-1].Err, Took: took}
	if o.Valid() != nil {
		return e
	}
	e.Journal[n-1] = o
	return e
}

// Valid tells why the outcome is not one: it never is, any output and error may come from a step.
func (o Outcome) Valid() error { return nil }
