package answer

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/mlophez/polix-ai/internal/app/agent"
	"github.com/mlophez/polix-ai/internal/app/diff"
	"github.com/mlophez/polix-ai/internal/app/hook"
	"github.com/mlophez/polix-ai/internal/app/risk"
	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// expand replaces the placeholders of the event (see expandPlaceholders), the variables and the measures in s. The diff
// is read only when s holds a measure placeholder, and measured over the globs of the `changed` of the `when` of the
// entry, else whole. {commit} and {subject} are the short hash and the subject of the commit just made on
// post_commit, read only when s holds one of them, and an empty text when the commit cannot be read.
//
// The text of an entry of guardrails.protected_files is literal, its glob and its reason as written: only the {path}
// its message starts with expands.
func (r *pass) expand(s string) string {
	if !strings.Contains(s, "{") {
		return s
	}
	if r.entry.From == protectedFilesShortcut {
		if rest, ok := strings.CutPrefix(s, "{path}"); ok {
			return r.ev.Event.Path + rest
		}
		return s
	}
	branch := r.branch()
	vars := branchVars(r.ev.Workflow, branch)
	var measures map[string]string
	if usesMeasures(s) {
		d, measured := r.diff()
		scope := r.whenScope()
		if r.waiting() {
			return s
		}
		measures = measureValues(d.Narrow(scope), r.ev.Workflow.Weights, measured)
	}
	var commit hook.Commit
	if r.onCommit() && usesCommit(s) {
		commit, _ = r.commit()
		if r.waiting() {
			return s
		}
	}
	return expandPlaceholders(s, r.ev.Event, r.ev.Root, branch, vars, measures, commit)
}

// whenScope returns the globs of the `changed` of the `when` of the entry, expanded without the measures, so a glob
// never asks for the diff it scopes; nil without one.
func (r *pass) whenScope() []string {
	globs, _ := r.entry.When.Strings("changed")
	if len(globs) == 0 {
		return nil
	}
	branch := r.branch()
	vars := branchVars(r.ev.Workflow, branch)
	scope := make([]string, len(globs))
	for i, g := range globs {
		scope[i] = expandPlaceholders(g, r.ev.Event, r.ev.Root, branch, vars, nil, hook.Commit{})
	}
	return scope
}

// branchVars returns the variables of the workflow for the branch; one whose expression does not match is "".
func branchVars(wf workflow.Workflow, branch string) map[string]string {
	vars := map[string]string{}
	for name, v := range wf.Vars {
		re, err := regexp.Compile(v.Branch)
		if err != nil {
			continue
		}
		if m := re.FindStringSubmatch(branch); m != nil {
			vars[name] = m[0]
			if len(m) > 1 {
				vars[name] = m[1]
			}
		}
	}
	return vars
}

// expandPlaceholders replaces {path}, {command}, {branch}, {commit}, {subject}, {skill}, {root}, {abs_path}, {agent},
// {session}, {actor}, {event}, {exit_code}, the variables and the measures in s. The measures are the values of
// {changed_lines}, {changed_files} and {risk_score} (see measureValues); nil leaves them as they are. {commit} and
// {subject} take the hash and the subject of commit, and {skill} the name of the skill of the event, prefix included.
// {root} is root and {abs_path} the absolute path of the edit, both native paths the shell already cleaned. A value
// the event does not hold is an empty text, {exit_code} too when the agent did not give it, never 0: the validator
// rejects each placeholder on the events that never give it (workflow.placeholderEvents).
func expandPlaceholders(s string, ev agent.Event, root, branch string, vars, measures map[string]string,
	commit hook.Commit) string {
	if !strings.Contains(s, "{") {
		return s
	}
	exit := ""
	if ev.HasExitCode {
		exit = strconv.Itoa(ev.ExitCode)
	}
	repl := []string{"{path}", ev.Path, "{command}", ev.Command, "{branch}", branch, "{commit}", commit.Hash,
		"{subject}", commit.Subject, "{skill}", ev.Skill, "{root}", root, "{abs_path}", ev.AbsPath, "{agent}", ev.Agent,
		"{session}", ev.Session, "{actor}", ev.Actor, "{event}", ev.Name, "{exit_code}", exit}
	for k, v := range measures {
		repl = append(repl, "{"+k+"}", v)
	}
	for k, v := range vars {
		repl = append(repl, "{"+k+"}", v)
	}
	return strings.NewReplacer(repl...).Replace(s)
}

// measureValues returns the values of the measure placeholders of d, with the weights of the risk score: integers,
// or "?" for each when the diff could not be measured, and "?" for the risk score when the weights are not valid.
func measureValues(d diff.Diff, weights []workflow.Weight, measured bool) map[string]string {
	if !measured {
		return map[string]string{"changed_lines": "?", "changed_files": "?", "risk_score": "?"}
	}
	score := "?"
	rk := risk.Risk{Weights: weights}
	if err := rk.Valid(); err == nil {
		score = strconv.Itoa(rk.Score(d))
	}
	return map[string]string{
		"changed_lines": strconv.Itoa(d.Lines()),
		"changed_files": strconv.Itoa(d.Count()),
		"risk_score":    score,
	}
}

// usesCommit reports whether s holds {commit} or {subject}, so the commit just made is read only when a string needs
// it.
func usesCommit(s string) bool {
	return strings.Contains(s, "{commit}") || strings.Contains(s, "{subject}")
}

// usesMeasures reports whether s holds a measure placeholder, so the diff is read only when a string needs it.
func usesMeasures(s string) bool {
	return strings.Contains(s, "{changed_lines}") || strings.Contains(s, "{changed_files}") ||
		strings.Contains(s, "{risk_score}")
}
