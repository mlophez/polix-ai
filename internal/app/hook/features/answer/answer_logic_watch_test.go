package answer

import (
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mlophez/polix-ai/internal/app/agent"
	"github.com/mlophez/polix-ai/internal/app/hook"
	"github.com/mlophez/polix-ai/internal/app/rule"
	"github.com/mlophez/polix-ai/internal/app/state"
	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// watchYAML is a workflow that watches the edits: AGENTS.md is protected, and post_command injects a context.
const watchYAML = "version: 1\nguardrails:\n  protected_files: [AGENTS.md]\n" +
	"on:\n  post_command:\n    - action: { inject: { text: after, always: true } }\n"

// command returns the evaluation of event name of the main session with the workflow of yaml, for the command line
// and the id of the call of the tool.
func command(t *testing.T, yaml, name, line, toolUse string) hook.Evaluation {
	t.Helper()
	ev := eval(t, yaml, name)
	ev.Event.Command, ev.Event.ToolUse = line, toolUse
	if err := ev.Valid(); err != nil {
		t.Fatal(err)
	}
	return ev
}

// following returns ev with one more event of the call after it, as the pre_commit after the pre_command of a line
// that commits.
func following(ev hook.Evaluation) hook.Evaluation {
	ev.Remaining = 1
	return ev
}

// invalid returns ev with a workflow that cannot be used.
func invalid(ev hook.Evaluation) hook.Evaluation {
	ev.Invalid = errors.New("guardrails: unknown key")
	return ev
}

// snapshotLine is the observed snapshot line of the main session for key, on the tree hash and the commit c1.
func snapshotLine(key, hash string) entry {
	return entry{Kind: kindObserved, Outcome: state.OutcomeSnapshot, Agent: "claude", Session: "s1",
		Event: workflow.PreCommand, Actor: "session", Branch: "main", Key: key, Hash: hash, Head: "c1"}
}

// asked returns the steps of steps that match.
func asked(steps []hook.Step, match func(hook.Step) bool) []hook.Step {
	var out []hook.Step
	for _, s := range steps {
		if match(s) {
			out = append(out, s)
		}
	}
	return out
}

// AC1, AC9, AC10: a pre_command that no protection denies writes one snapshot line, with the hash, the HEAD commit
// and the key, the id of the call or else the command line, when the workflow watches; without a watching
// workflow, with an invalid one, on a denied command or on a pre_command a pre_commit follows nothing is hashed nor
// written.
func TestWatchSnapshot(t *testing.T) {
	f := facts{branch: "main", head: "c1", hashes: []string{"h0"}}
	for name, c := range map[string]struct {
		yaml, line, toolUse, key string
	}{
		"protected": {watchYAML, "python3 script.py", "toolu_1", "toolu_1"},
		"pre_edit":  {"version: 1\non:\n  pre_edit:\n    - action: { inject: x }\n", "make", "", "make"},
		"format":    {"version: 1\nguardrails:\n  format_on_edit:\n    - run: \"gofmt -w {path}\"\n", "ls", "t", "t"},
	} {
		out, steps := walk(t, command(t, c.yaml, workflow.PreCommand, c.line, c.toolUse), f)
		obs := observed(steps)
		want := entry{Kind: kindObserved, Outcome: state.OutcomeSnapshot, Agent: "claude", Session: "s1",
			Event: workflow.PreCommand, Actor: "session", Branch: "main", Key: c.key, Hash: "h0", Head: "c1"}
		if out.Answer.Block || len(obs) != 1 || obs[0] != want {
			t.Errorf("%s: answer %+v, observed %+v", name, out.Answer, obs)
		}
	}

	for name, ev := range map[string]hook.Evaluation{
		"not watching": command(t, "version: 1\non:\n  pre_command:\n    - action: { inject: { text: x, always: true } }\n"+
			builtinOff, workflow.PreCommand, "ls", "toolu_1"),
		"invalid":           invalid(command(t, watchYAML, workflow.PreCommand, "ls", "toolu_1")),
		"denied":            command(t, watchYAML, workflow.PreCommand, "rm AGENTS.md", "toolu_1"),
		"before pre_commit": following(command(t, watchYAML, workflow.PreCommand, "git commit -m x", "toolu_1")),
	} {
		out, steps := walk(t, ev, f)
		if hashed := asked(steps, func(s hook.Step) bool { return s.Hash }); len(hashed) > 0 || len(observed(steps)) > 0 {
			t.Errorf("%s: hashed %d times, observed %+v", name, len(hashed), observed(steps))
		}
		if name == "denied" && (!out.Answer.Block ||
			!slices.Equal(out.Answer.Reasons, []string{"AGENTS.md is protected in polix.yaml: only a person changes it."})) {
			t.Errorf("rm AGENTS.md is not denied before it runs: %+v", out.Answer)
		}
	}
}

// AC2: a post_command whose command changed a protected path follows its pre_edit, which asks for the restore of that
// path from the tree of the snapshot, starts a new epoch, refuses naming the path and logs the denial of
// protected_files; the other changed paths are not restored, and the entries of post_command do not run.
func TestWatchRestore(t *testing.T) {
	ev := command(t, watchYAML, workflow.PostCommand, "python3 script.py", "toolu_1")
	f := facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"AGENTS.md", "main.go"},
		state: stateOf(snapshotLine("toolu_1", "old"))}
	ans, steps, out := wholeCall(t, ev, f)

	compares := asked(steps, func(s hook.Step) bool { return s.Compare != "" })
	if len(compares) != 1 || compares[0].Compare != "old" || compares[0].Tree != "new" {
		t.Fatalf("comparisons %+v", compares)
	}
	restores := restoresOf(steps)
	if len(restores) != 1 || !slices.Equal(restores[0].Restore, []string{"AGENTS.md"}) || restores[0].Source != "old" {
		t.Fatalf("restores %+v", restores)
	}
	reason := "AGENTS.md is protected in polix.yaml: only a person changes it. A command changed AGENTS.md and polix " +
		"put it back."
	if !ans.Block || !slices.Equal(ans.Reasons, []string{reason}) || len(ans.Contexts) > 0 || len(ans.Warnings) > 0 {
		t.Fatalf("answer %+v", ans)
	}
	if out.Facts.Epoch != 1 {
		t.Fatalf("the restore did not start a new epoch: %d", out.Facts.Epoch)
	}
	denials := decided(steps, "deny")
	if len(denials) != 1 || denials[0].Action != protectedFilesShortcut || denials[0].Reason != reason {
		t.Fatalf("denials %+v", denials)
	}
}

// AC8: a restore that fails refuses with the path and the error, logs the denial with it and warns the user to put
// the file back by hand.
func TestWatchRestoreFails(t *testing.T) {
	ev := command(t, watchYAML, workflow.PostCommand, "python3 script.py", "toolu_1")
	f := facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"AGENTS.md"},
		state:      stateOf(snapshotLine("toolu_1", "old")),
		restoreErr: errors.New("AGENTS.md: permission denied")}
	ans, steps, _ := wholeCall(t, ev, f)
	reason := "AGENTS.md is protected in polix.yaml: only a person changes it. A command changed AGENTS.md and polix " +
		"could not put it back (AGENTS.md: permission denied)."
	if !ans.Block || !slices.Equal(ans.Reasons, []string{reason}) || len(ans.Warnings) != 1 ||
		!strings.Contains(ans.Warnings[0], "put it back by hand") {
		t.Fatalf("answer %+v", ans)
	}
	for _, e := range appended(steps) {
		if e.Kind == kindDecision && e.Outcome == "deny" && e.Reason != reason {
			t.Fatalf("denial %+v", e)
		}
	}
}

// AC5: when HEAD moved between the snapshot and the post_command nothing is compared nor restored, and a skip of
// builtin is logged.
func TestWatchHeadMoved(t *testing.T) {
	ev := command(t, watchYAML, workflow.PostCommand, "git pull", "toolu_1")
	f := facts{branch: "main", head: "c2", hashes: []string{"new"}, trees: []string{"AGENTS.md"},
		state: stateOf(snapshotLine("toolu_1", "old"))}
	out, steps := walk(t, ev, f)
	if acts := asked(steps, func(s hook.Step) bool { return s.Compare != "" || s.Restore != nil || s.Hash }); len(acts) > 0 {
		t.Fatalf("steps %+v", acts)
	}
	if out.Answer.Block {
		t.Fatalf("answer %+v", out.Answer)
	}
	var skips []entry
	for _, e := range appended(steps) {
		if e.Kind == kindDecision && e.Action == builtinProtection {
			skips = append(skips, e)
		}
	}
	if len(skips) != 1 || skips[0].Action != builtinProtection || skips[0].Outcome != "skip" {
		t.Fatalf("decisions %+v", skips)
	}
}

// AC7: without a snapshot nothing is compared, with an unknown hash nothing is compared nor refused, and two trees
// that cannot be compared refuse nothing and warn the user.
func TestWatchNothingToCompare(t *testing.T) {
	snap := stateOf(snapshotLine("toolu_1", "old"))
	for name, c := range map[string]struct {
		f       facts
		compare bool
		warning string
	}{
		"no snapshot":  {facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"AGENTS.md"}}, false, ""},
		"other key":    {facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"AGENTS.md"}, state: stateOf(snapshotLine("toolu_9", "old"))}, false, ""},
		"unknown hash": {facts{branch: "main", head: "c1", trees: []string{"AGENTS.md"}, state: snap}, false, ""},
		"unreadable":   {facts{branch: "main", head: "c1", hashes: []string{"new"}, stateErr: errors.New("broken"), state: snap}, false, ""},
		"compare fails": {facts{branch: "main", head: "c1", hashes: []string{"new"}, treeErr: errors.New("bad object"),
			state: snap}, true, "polix cannot compare the content before and after the command (bad object)"},
	} {
		out, steps := walk(t, command(t, watchYAML, workflow.PostCommand, "python3 script.py", "toolu_1"), c.f)
		compares := asked(steps, func(s hook.Step) bool { return s.Compare != "" })
		restores := asked(steps, func(s hook.Step) bool { return s.Restore != nil })
		if (len(compares) > 0) != c.compare || len(restores) > 0 || out.Answer.Block {
			t.Errorf("%s: compares %+v, restores %+v, answer %+v", name, compares, restores, out.Answer)
		}
		warned := slices.ContainsFunc(out.Answer.Warnings, func(w string) bool { return strings.Contains(w, "compare") })
		if c.warning == "" && warned || c.warning != "" && !strings.HasPrefix(strings.Join(out.Answer.Warnings, "\n"), c.warning) {
			t.Errorf("%s: warnings %q", name, out.Answer.Warnings)
		}
	}
}

// AC3: a post_command follows a pre_edit of each path its command changed, then a post_edit of each one that still
// exists, in the order of the comparison, in the session, by the actor and the agent of the command, located inside
// the root, and itself last, watched; a pre_edit carries the tree of the snapshot.
func TestWatchFollows(t *testing.T) {
	ev := command(t, watchYAML, workflow.PostCommand, "python3 gen.py", "toolu_1")
	f := facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"main.go", "AGENTS.md", "docs/a.md"},
		state: stateOf(snapshotLine("toolu_1", "old"))}
	out, steps := walk(t, ev, f)
	paths := []string{"main.go", "AGENTS.md", "docs/a.md"}
	var want []agent.Event
	for _, name := range []string{workflow.PreEdit, workflow.PostEdit} {
		for _, p := range paths {
			e := agent.Event{Name: name, Agent: agent.Claude, Session: "s1", Actor: agent.ActorSession,
				Cwd: ev.Root, Path: p, AbsPath: filepath.Join(ev.Root, filepath.FromSlash(p)), ByCommand: true}
			if name == workflow.PreEdit {
				e.Snapshot, e.CommandKey = "old", "toolu_1"
			}
			want = append(want, e)
		}
	}
	watched := ev.Event
	watched.Watched = true
	want = append(want, watched)
	if !reflect.DeepEqual(out.Follow, want) {
		t.Fatalf("follow %+v, want %+v", out.Follow, want)
	}
	if restores := restoresOf(steps); len(restores) > 0 || out.Answer.Block || len(out.Answer.Contexts) > 0 {
		t.Fatalf("the post_command itself restored or answered: %+v, %+v", restores, out.Answer)
	}

	// The post_command that follows watches nothing again and evaluates its entries.
	last := with(t, ev, func(e *agent.Event) { *e = watched })
	out, steps = walk(t, last, f)
	if len(out.Follow) > 0 || len(asked(steps, func(s hook.Step) bool { return s.Compare != "" })) > 0 ||
		!slices.Equal(out.Answer.Contexts, []string{"after"}) {
		t.Fatalf("watched post_command: follow %+v, answer %+v", out.Follow, out.Answer)
	}

	// The other events never follow.
	if out, _ := walk(t, command(t, watchYAML, workflow.PreCommand, "python3 gen.py", "toolu_1"), f); len(out.Follow) > 0 {
		t.Fatalf("a pre_command follows %+v", out.Follow)
	}
}

// AC6: past 25 changed paths every one follows with a pre_edit flagged to evaluate only its blocks, and no post_edit:
// the agent gets one context with the count, logged as an inform of builtin, and the protected path among them is
// still restored; 25 paths follow with their pre_edit and post_edit as usual.
func TestWatchTooManyEdits(t *testing.T) {
	paths := func(n int) []string {
		out := []string{"AGENTS.md"}
		for i := range n {
			out = append(out, "gen/f"+strconv.Itoa(i)+".go")
		}
		return out
	}
	snap := stateOf(snapshotLine("toolu_1", "old"))
	ev := command(t, watchYAML, workflow.PostCommand, "make gen", "toolu_1")

	out, _ := walk(t, ev, facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: paths(26), state: snap})
	count := "A command changed 27 files, more than 25: polix did not evaluate them as edits"
	counted := slices.ContainsFunc(out.Answer.Contexts, func(c string) bool { return strings.HasPrefix(c, count) })
	if len(out.Follow) != 28 || !counted || len(out.Answer.Contexts) != 1 {
		t.Fatalf("follow %d, answer %+v", len(out.Follow), out.Answer)
	}
	for _, e := range out.Follow[:27] {
		if e.Name != workflow.PreEdit || !e.BlocksOnly {
			t.Fatalf("event %+v", e)
		}
	}
	ans, steps, _ := wholeCall(t, ev, facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: paths(26),
		state: snap})
	if restores := restoresOf(steps); len(restores) != 1 || !slices.Equal(restores[0].Restore, []string{"AGENTS.md"}) ||
		!ans.Block {
		t.Fatalf("restores %+v, answer %+v", restores, ans)
	}
	if informs := decided(steps, "inform"); len(informs) != 1 || informs[0].Action != builtinProtection ||
		!strings.HasPrefix(informs[0].Reason, count) {
		t.Fatalf("informs %+v", informs)
	}

	out, steps = walk(t, ev, facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: paths(24), state: snap})
	if len(out.Follow) != 51 || len(decided(steps, "inform")) > 0 {
		t.Fatalf("25 paths: follow %d, answer %+v", len(out.Follow), out.Answer)
	}
}

// AC-06, CUJ-06: past 25 changed paths the block of a pre_edit still puts its path back among 31 and refuses the
// command with the reason of the entry, the inject of the Markdown files is not evaluated, the Markdown files stay,
// no post_edit nor entry of post_command runs, and the agent still gets the notice of the count.
func TestWatchTooManyEditsBlocks(t *testing.T) {
	yaml := strings.Replace(blockYAML, "on:\n  pre_edit:\n",
		"on:\n  pre_edit:\n    - when: { path: \"*.md\" }\n      action: { inject: \"md rule\" }\n", 1)
	trees := []string{"a.go"}
	for i := 1; i <= 30; i++ {
		trees = append(trees, "f"+strconv.Itoa(i)+".md")
	}
	ev := command(t, yaml, workflow.PostCommand, "make gen", "toolu_1")
	f := facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: trees,
		state: stateOf(snapshotLine("toolu_1", "old"))}
	ans, steps, _ := wholeCall(t, ev, f)

	lit1 := "a.go needs /polix:grill-me first. A command changed a.go and polix put it back."
	if r := restoresOf(steps); !ans.Block || !slices.Equal(ans.Reasons, []string{lit1}) || len(r) != 1 ||
		!slices.Equal(r[0].Restore, []string{"a.go"}) {
		t.Fatalf("answer %+v, restores %+v", ans, r)
	}
	count := "A command changed 31 files, more than 25: polix did not evaluate them as edits"
	if len(ans.Contexts) != 1 || !strings.HasPrefix(ans.Contexts[0], count) {
		t.Fatalf("contexts %q", ans.Contexts)
	}
	if slices.Contains(ans.Contexts, "md rule") || slices.Contains(ans.Contexts, "command done") || len(runs(steps)) > 0 {
		t.Fatalf("something past the blocks was evaluated: %+v", ans)
	}
}

// derivedYAML protects src/a.go, formats every edit, and before an edit injects the rules of its path and blocks.
const derivedYAML = `version: 1
guardrails:
  protected_files: [src/a.go]
  format_on_edit:
    - run: "gofmt -w {path}"
on:
  pre_edit:
    - action: { inject: { rules: "{path}" } }
    - action: { block: "No hay plan" }
`

// followed returns the evaluation of the edit name of src/c.go that a command made, as a post_command of the
// workflow of yaml follows it.
func followed(t *testing.T, yaml, name string) hook.Evaluation {
	t.Helper()
	ev := command(t, yaml, workflow.PostCommand, "python3 gen.py", "toolu_1")
	out, _ := walk(t, ev, facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"src/c.go"},
		state: stateOf(snapshotLine("toolu_1", "old"))})
	for _, e := range out.Follow {
		if e.Name == name {
			return with(t, ev, func(ev *agent.Event) { *ev = e })
		}
	}
	t.Fatalf("no %s of src/c.go follows: %+v", name, out.Follow)
	return hook.Evaluation{}
}

// AC-01, AC-07: a pre_edit a command made gets the rules of its path as context, and its block puts the path back
// from the snapshot and refuses the command, logged as a denial of its entry, as one of a protected path, which comes
// first, does with its own message; the same entry refuses an edit of the edit tool without a restore. The entries
// that only inform (an inject, a failing run) reach the agent as context, logged as inform, and put nothing back.
func TestWatchDerivedPreEdit(t *testing.T) {
	f := facts{branch: "main", hashes: []string{"h"}, rules: []rule.Rule{{ID: "GO-1", Description: "uno",
		Scope: []string{"src/**"}}}}
	pre := followed(t, derivedYAML, workflow.PreEdit)
	out, steps := walk(t, pre, f)
	reason := "No hay plan A command changed src/c.go and polix put it back."
	if !out.Answer.Block || !slices.Equal(out.Answer.Reasons, []string{reason}) || len(out.Answer.Contexts) != 1 ||
		!strings.Contains(out.Answer.Contexts[0], "- GO-1: uno") || len(out.Follow) > 0 {
		t.Fatalf("answer %+v", out.Answer)
	}
	if r := restoresOf(steps); len(r) != 1 || !slices.Equal(r[0].Restore, []string{"src/c.go"}) || r[0].Source != "old" {
		t.Fatalf("restores %+v", r)
	}
	if d := decided(steps, "deny"); len(d) != 1 || d[0].Action != workflow.VerbBlock || d[0].Reason != reason ||
		len(decided(steps, "block")) > 0 {
		t.Fatalf("decisions %+v", appended(steps))
	}

	protected := with(t, pre, func(e *agent.Event) {
		e.Path, e.AbsPath = "src/a.go", filepath.Join(pre.Root, "src", "a.go")
	})
	out, steps = walk(t, protected, f)
	reason = "src/a.go is protected in polix.yaml: only a person changes it. A command changed src/a.go and polix " +
		"put it back."
	if !out.Answer.Block || !slices.Equal(out.Answer.Reasons, []string{reason}) || len(out.Answer.Contexts) > 0 ||
		len(decided(steps, "deny")) != 1 || decided(steps, "deny")[0].Action != protectedFilesShortcut {
		t.Fatalf("protected: answer %+v, decisions %+v", out.Answer, appended(steps))
	}

	tool := edit(t, eval(t, derivedYAML, workflow.PreEdit), workflow.PreEdit, "src/b.go", agent.ActorSession)
	out, steps = walk(t, tool, f)
	if !out.Answer.Block || !slices.Equal(out.Answer.Reasons, []string{"No hay plan"}) ||
		len(decided(steps, "block")) != 1 || len(restoresOf(steps)) > 0 {
		t.Fatalf("the edit tool: answer %+v", out.Answer)
	}

	// CUJ-08: nothing blocks, so the entries inform and nothing is put back.
	yaml := "version: 1\non:\n  pre_edit:\n    - when: { path: \"*.go\" }\n      action: { inject: { rules: \"{path}\" } }\n" +
		"    - when: { path: \"*.go\" }\n      action: { run: [lint, \"{path}\"] }\n"
	inform := followed(t, yaml, workflow.PreEdit)
	out, steps = walk(t, inform, facts{branch: "main", hashes: []string{"h", "h"}, runErr: errors.New("exit status 2"),
		rules: f.rules})
	text := strings.Join(out.Answer.Contexts, "\n")
	if out.Answer.Block || !strings.Contains(text, "- GO-1: uno") ||
		!strings.Contains(text, "lint src/c.go failed: exit status 2") ||
		len(decided(steps, "inform")) != 1 || len(decided(steps, "injected")) != 1 || len(restoresOf(steps)) > 0 {
		t.Fatalf("informs: answer %+v, decisions %+v", out.Answer, appended(steps))
	}
}

// AC3, AC4: a post_edit a command made runs format_on_edit on its path, and a failure reaches the agent as context;
// a failing run of a pre_edit a command made informs too.
func TestWatchDerivedRuns(t *testing.T) {
	f := facts{branch: "main", hashes: []string{"h", "h"}, runErr: errors.New("exit status 2")}
	post := followed(t, derivedYAML, workflow.PostEdit)
	out, steps := walk(t, post, f)
	if got := runs(steps); len(got) != 1 || !slices.Equal(got[0], []string{"gofmt", "-w", "src/c.go"}) {
		t.Fatalf("runs %q", got)
	}
	if out.Answer.Block || len(out.Answer.Contexts) != 1 ||
		!strings.HasPrefix(out.Answer.Contexts[0], "gofmt -w src/c.go failed: exit status 2") {
		t.Fatalf("answer %+v", out.Answer)
	}

	yaml := "version: 1\non:\n  pre_edit:\n    - action: { run: [lint, \"{path}\"] }\n    - action: { inject: { text: x, always: true } }\n"
	pre := followed(t, yaml, workflow.PreEdit)
	out, steps = walk(t, pre, f)
	if out.Answer.Block || len(out.Answer.Contexts) != 2 ||
		!strings.HasPrefix(out.Answer.Contexts[0], "lint src/c.go failed: exit status 2") ||
		out.Answer.Contexts[1] != "x" || len(decided(steps, "inform")) != 1 {
		t.Fatalf("pre_edit: answer %+v, decisions %+v", out.Answer, appended(steps))
	}
}

// AC9: two snapshots of different keys pair with their own post_command, and without an id the command line pairs
// them.
func TestWatchPairs(t *testing.T) {
	st := stateOf(snapshotLine("toolu_1", "a"), snapshotLine("toolu_2", "b"),
		snapshotLine("make gen", "c"))
	f := facts{branch: "main", head: "c1", hashes: []string{"new"}, state: st}
	for key, want := range map[string]string{"toolu_1": "a", "toolu_2": "b", "": "c"} {
		_, steps := walk(t, command(t, watchYAML, workflow.PostCommand, "make gen", key), f)
		compares := asked(steps, func(s hook.Step) bool { return s.Compare != "" })
		if len(compares) != 1 || compares[0].Compare != want {
			t.Errorf("%q: comparisons %+v, want from %s", key, compares, want)
		}
	}
}

// A path the command removed follows with a pre_edit, after the others, but never with a post_edit, so format_on_edit
// never runs on a file that no longer exists; a protected path it removed is put back.
func TestWatchRemoved(t *testing.T) {
	ev := command(t, watchYAML, workflow.PostCommand, "git mv a.go b.go", "toolu_1")
	f := facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"AGENTS.md", "a.go", "b.go"},
		removed: []string{"AGENTS.md", "a.go"}, state: stateOf(snapshotLine("toolu_1", "old"))}
	out, _ := walk(t, ev, f)
	var pre, post []string
	for _, e := range out.Follow {
		switch {
		case e.Name == workflow.PreEdit && e.Removed:
			pre = append(pre, e.Path+" removed")
		case e.Name == workflow.PreEdit:
			pre = append(pre, e.Path)
		case e.Name == workflow.PostEdit:
			post = append(post, e.Path)
		}
	}
	if !slices.Equal(pre, []string{"b.go", "AGENTS.md removed", "a.go removed"}) || !slices.Equal(post, []string{"b.go"}) {
		t.Fatalf("follow %+v", out.Follow)
	}
	if _, steps, _ := wholeCall(t, ev, f); len(restoresOf(steps)) != 1 ||
		!slices.Equal(restoresOf(steps)[0].Restore, []string{"AGENTS.md"}) {
		t.Fatalf("restores %+v", restoresOf(steps))
	}
}

// A post_command that finds its snapshot writes a watched line with its key, and a snapshot followed by a watched
// line of its key is not compared again: a post_command of the same command line without a snapshot of its own
// compares nothing; a newer snapshot of the key is compared.
func TestWatchSnapshotUsedOnce(t *testing.T) {
	watched := entry{Kind: kindObserved, Outcome: state.OutcomeWatched, Agent: "claude", Session: "s1",
		Event: workflow.PostCommand, Actor: "session", Branch: "main", Head: "c1", Key: "make gen"}
	ev := command(t, watchYAML, workflow.PostCommand, "make gen", "")
	f := facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"AGENTS.md"},
		state: stateOf(snapshotLine("make gen", "old"))}
	_, steps, _ := wholeCall(t, ev, f)
	if obs := observed(steps); len(obs) != 1 || obs[0] != watched {
		t.Fatalf("observed %+v, want %+v", obs, watched)
	}

	for name, c := range map[string]struct {
		entries []entry
		compare bool
	}{
		"used":              {[]entry{snapshotLine("make gen", "old"), watched}, false},
		"newer snapshot":    {[]entry{snapshotLine("make gen", "a"), watched, snapshotLine("make gen", "b")}, true},
		"watched other key": {[]entry{snapshotLine("make gen", "old"), func() entry { w := watched; w.Key = "ls"; return w }()}, true},
	} {
		f.state = stateOf(c.entries...)
		out, steps := walk(t, ev, f)
		compares := asked(steps, func(s hook.Step) bool { return s.Compare != "" })
		if (len(compares) > 0) != c.compare || !c.compare && (out.Answer.Block || len(observed(steps)) > 0) {
			t.Errorf("%s: compares %+v, answer %+v, observed %+v", name, compares, out.Answer, observed(steps))
		}
	}
}

// AC5: a snapshot records the commit of refs/stash, and when refs/stash moved before the post_command (a git stash)
// nothing is compared nor restored, and a skip of builtin is logged.
func TestWatchStashMoved(t *testing.T) {
	_, steps := walk(t, command(t, watchYAML, workflow.PreCommand, "git stash", "toolu_1"),
		facts{branch: "main", head: "c1", hashes: []string{"h0"}, refs: "s1"})
	if obs := observed(steps); len(obs) != 1 || obs[0].Refs != "s1" {
		t.Fatalf("observed %+v", obs)
	}

	snap := snapshotLine("toolu_1", "old")
	snap.Refs = "s1"
	ev := command(t, watchYAML, workflow.PostCommand, "git stash", "toolu_1")
	out, steps := walk(t, ev, facts{branch: "main", head: "c1", refs: "s2", hashes: []string{"new"},
		trees: []string{"AGENTS.md"}, state: stateOf(snap)})
	if acts := asked(steps, func(s hook.Step) bool { return s.Compare != "" || s.Restore != nil }); len(acts) > 0 ||
		out.Answer.Block {
		t.Fatalf("steps %+v, answer %+v", acts, out.Answer)
	}
	if skips := decided(steps, "skip"); len(skips) != 1 || skips[0].Action != builtinProtection ||
		!strings.HasPrefix(skips[0].Reason, `the stash or the operation of git in progress went from "s1" to "s2"`) {
		t.Fatalf("skips %+v", skips)
	}
}

// Each protected path is put back by a step of its own, those the command removed last, so a path renamed only in
// case is removed before its own name is written back; a path that cannot be put back is refused with its own error
// and named alone in the warning, while the other one is refused as put back; each refusal is the message of its item,
// with its reason if any, followed by the sentence of the restore.
func TestWatchRestoreEachPath(t *testing.T) {
	yaml := "version: 1\nguardrails:\n  protected_files:\n    - { path: AGENTS.md, reason: Ask your human. }\n" +
		"    - CLAUDE.md\n    - claude.md\n"
	ev := command(t, yaml, workflow.PostCommand, "python3 x.py", "toolu_1")
	f := facts{branch: "main", head: "c1", hashes: []string{"new"},
		trees: []string{"AGENTS.md", "CLAUDE.md", "claude.md"}, removed: []string{"CLAUDE.md"},
		state:       stateOf(snapshotLine("toolu_1", "old")),
		restoreErrs: map[string]error{"AGENTS.md": errors.New("permission denied")}}
	ans, steps, out := wholeCall(t, ev, f)
	var order []string
	for _, s := range restoresOf(steps) {
		order = append(order, s.Restore...)
	}
	if !slices.Equal(order, []string{"AGENTS.md", "claude.md", "CLAUDE.md"}) {
		t.Fatalf("restores %q", order)
	}
	want := []string{
		"AGENTS.md is protected in polix.yaml: Ask your human. A command changed AGENTS.md and polix could not put it " +
			"back (permission denied).",
		"claude.md is protected in polix.yaml: only a person changes it. A command changed claude.md and polix put it " +
			"back.",
		"CLAUDE.md is protected in polix.yaml: only a person changes it. A command changed CLAUDE.md and polix put it " +
			"back.",
	}
	if !ans.Block || !slices.Equal(ans.Reasons, want) || len(ans.Warnings) != 1 ||
		!strings.HasPrefix(ans.Warnings[0], "polix could not put back AGENTS.md after a command changed it") {
		t.Fatalf("answer %+v", ans)
	}
	if out.Facts.Epoch != 3 {
		t.Fatalf("the restores started %d epochs, want 3", out.Facts.Epoch)
	}
}

// AC5: a merge that stopped on its conflicts, seen in the refs git moves without HEAD, leaves the files alone.
func TestWatchOperationInProgress(t *testing.T) {
	ev := command(t, watchYAML, workflow.PostCommand, "git merge other", "toolu_1")
	out, steps := walk(t, ev, facts{branch: "main", head: "c1", refs: "MERGE_HEAD c9", hashes: []string{"new"},
		trees: []string{"AGENTS.md", "main.go"}, state: stateOf(snapshotLine("toolu_1", "old"))})
	if acts := asked(steps, func(s hook.Step) bool { return s.Compare != "" || s.Restore != nil }); len(acts) > 0 ||
		out.Answer.Block || len(out.Follow) > 0 {
		t.Fatalf("steps %+v, answer %+v, follow %+v", acts, out.Answer, out.Follow)
	}
}

// The snapshot comes after the entries of pre_command: a pre_command one of them blocks writes none and computes no
// hash for it, and one whose run may rewrite files records the content of the epoch the run left.
func TestWatchSnapshotAfterEntries(t *testing.T) {
	blocked := "version: 1\nguardrails:\n  protected_files: [AGENTS.md]\non:\n  pre_command:\n" +
		"    - action: { block: \"No hay plan\" }\n"
	out, steps := walk(t, command(t, blocked, workflow.PreCommand, "make", "toolu_1"),
		facts{branch: "main", head: "c1", hashes: []string{"h0"}})
	if !out.Answer.Block || len(observed(steps)) > 0 {
		t.Fatalf("answer %+v, observed %+v", out.Answer, observed(steps))
	}

	ran := "version: 1\nguardrails:\n  protected_files: [AGENTS.md]\non:\n  pre_command:\n" +
		"    - action: { run: { command: [gen], always: true } }\n"
	out, steps = walk(t, command(t, ran, workflow.PreCommand, "make", "toolu_1"),
		facts{branch: "main", head: "c1", hashes: []string{"h0", "h1"}})
	if obs := observed(steps); out.Answer.Block || len(obs) != 1 || obs[0].Outcome != state.OutcomeSnapshot ||
		obs[0].Hash != "h1" {
		t.Fatalf("answer %+v, observed %+v", out.Answer, obs)
	}
}

// On a line that commits, the snapshot is written by its pre_commit, the last event before it runs, and only when
// neither the pre_commit nor the pre_command before it blocks: the pre_command alone writes none. A pre_commit whose
// commits all happen in another repository, to which the entries do not apply, still writes it.
func TestWatchSnapshotOnCommit(t *testing.T) {
	ran := "version: 1\nguardrails:\n  protected_files: [AGENTS.md]\n"
	blocked := ran + "on:\n  pre_commit:\n    - action: { block: \"No hay plan\" }\n"
	f := facts{branch: "main", head: "c1", hashes: []string{"h0"}}
	line := "git " + "commit -m x"

	pre := following(command(t, ran, workflow.PreCommand, line, "toolu_1"))
	if out, steps := walk(t, pre, f); out.Answer.Block || len(observed(steps)) > 0 {
		t.Fatalf("pre_command before a pre_commit: answer %+v, observed %+v", out.Answer, observed(steps))
	}
	out, steps := walk(t, command(t, ran, workflow.PreCommit, line, "toolu_1"), f)
	if obs := observed(steps); out.Answer.Block || len(obs) != 1 || obs[0].Outcome != state.OutcomeSnapshot ||
		obs[0].Key != "toolu_1" || obs[0].Hash != "h0" {
		t.Fatalf("pre_commit: answer %+v, observed %+v", out.Answer, obs)
	}
	if out, steps := walk(t, command(t, blocked, workflow.PreCommit, line, "toolu_1"), f); !out.Answer.Block ||
		len(observed(steps)) > 0 {
		t.Fatalf("blocking pre_commit: answer %+v, observed %+v", out.Answer, observed(steps))
	}
	outside := command(t, blocked, workflow.PreCommit, "git -C ../other commit -m x", "toolu_2")
	of := facts{branch: "main", head: "c1", hashes: []string{"h0"},
		foreign: map[string]bool{filepath.FromSlash("/repo/../other"): true}}
	out, steps = walk(t, outside, of)
	if obs := observed(steps); out.Answer.Block || len(obs) != 1 || obs[0].Outcome != state.OutcomeSnapshot ||
		obs[0].Key != "toolu_2" {
		t.Fatalf("pre_commit outside: answer %+v, observed %+v", out.Answer, obs)
	}
	after := command(t, ran, workflow.PreCommit, line, "toolu_1")
	after.Facts = after.Facts.Answered(agent.Answer{Block: true}, state.Record{})
	if out, steps := walk(t, after, f); len(observed(steps)) > 0 {
		t.Fatalf("pre_commit after a blocking pre_command: answer %+v, observed %+v", out.Answer, observed(steps))
	}
}

// blockYAML refuses a Go file before it is edited unless grill-me started, and gives a notice after every command.
const blockYAML = `version: 1
on:
  pre_edit:
    - when: { path: "*.go", not: { started: grill-me } }
      action: { block: "{path} needs /polix:grill-me first." }
  post_command:
    - action: { notify: "command done" }
`

// wholeCall evaluates ev and then the events its output follows with, as the shell does, each walk answered from f, and
// returns the merged answer, every step asked and the output of the last event.
func wholeCall(t *testing.T, ev hook.Evaluation, f facts) (agent.Answer, []hook.Step, Output) {
	t.Helper()
	var ans agent.Answer
	var all []hook.Step
	var fx hook.Facts
	var out Output
	queue := []agent.Event{ev.Event}
	for len(queue) > 0 {
		cur := ev
		cur.Event, cur.Remaining, cur.Facts, cur.Journal = queue[0], len(queue)-1, fx, nil
		queue = queue[1:]
		var steps []hook.Step
		out, steps = walk(t, cur, f)
		all = append(all, steps...)
		ans = ans.Merge(out.Answer)
		fx = out.Facts
		queue = append(queue, out.Follow...)
	}
	return ans, all, out
}

func restoresOf(steps []hook.Step) []hook.Step {
	return asked(steps, func(s hook.Step) bool { return s.Restore != nil })
}

// AC-01, CUJ-01, CUJ-02: a block of a pre_edit a command made puts that path back from the snapshot and refuses the
// command with the message of the entry and the sentence of the restore, logged as a denial of the entry; the free
// path stays as the command left it, and the entries of post_command do not run.
func TestWatchDerivedBlock(t *testing.T) {
	ev := command(t, blockYAML, workflow.PostCommand, "sed -i s/a/b/ a.go", "toolu_1")
	f := facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"a.go"},
		state: stateOf(snapshotLine("toolu_1", "old"))}
	ans, steps, _ := wholeCall(t, ev, f)
	lit1 := "a.go needs /polix:grill-me first. A command changed a.go and polix put it back."
	if !ans.Block || !slices.Equal(ans.Reasons, []string{lit1}) || slices.Contains(ans.Contexts, "command done") ||
		len(ans.Warnings) > 0 {
		t.Fatalf("answer %+v", ans)
	}
	if r := restoresOf(steps); len(r) != 1 || !slices.Equal(r[0].Restore, []string{"a.go"}) || r[0].Source != "old" {
		t.Fatalf("restores %+v", r)
	}
	if d := decided(steps, "deny"); len(d) != 1 || d[0].Action != workflow.VerbBlock || d[0].Reason != lit1 {
		t.Fatalf("denials %+v", d)
	}

	// A free file changed with it stays, and only the blocked one is put back.
	yaml := blockYAML + "guardrails:\n  format_on_edit:\n    - { path: \"*.md\", run: \"fmt {path}\" }\n"
	ev = command(t, yaml, workflow.PostCommand, "sed -i s/a/b/ a.go && echo new > b.md", "toolu_1")
	f.trees = []string{"a.go", "b.md"}
	ans, steps, _ = wholeCall(t, ev, f)
	if r := restoresOf(steps); !ans.Block || len(r) != 1 || !slices.Equal(r[0].Restore, []string{"a.go"}) ||
		!slices.Equal(ans.Reasons, []string{lit1}) || len(runs(steps)) > 0 || slices.Contains(ans.Contexts, "command done") {
		t.Fatalf("answer %+v, restores %+v, runs %q", ans, r, runs(steps))
	}

	// A restore that fails is told to the agent and to the user.
	f.trees, f.restoreErr = []string{"a.go"}, errors.New("disk full")
	ans, _, _ = wholeCall(t, command(t, blockYAML, workflow.PostCommand, "sed -i s/a/b/ a.go", "toolu_1"), f)
	lit3 := "a.go needs /polix:grill-me first. A command changed a.go and polix could not put it back (disk full)."
	lit4 := "polix could not put back a.go after a command changed it (disk full): put it back by hand"
	if !ans.Block || !slices.Equal(ans.Reasons, []string{lit3}) || !slices.Equal(ans.Warnings, []string{lit4}) {
		t.Fatalf("failed restore: answer %+v", ans)
	}
}

// AC-02: once a derived pre_edit blocks, no derived post_edit, no formatter and no entry of post_command runs, also for
// the paths that did not block.
func TestWatchRefusedRunsNothing(t *testing.T) {
	yaml := blockYAML + "guardrails:\n  format_on_edit:\n    - { run: \"fmt {path}\" }\n"
	ev := command(t, yaml, workflow.PostCommand, "make gen", "toolu_1")
	f := facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"b.md", "a.go", "c.md"},
		state: stateOf(snapshotLine("toolu_1", "old"))}
	ans, steps, _ := wholeCall(t, ev, f)
	if !ans.Block || len(runs(steps)) > 0 || slices.Contains(ans.Contexts, "command done") || len(ans.Contexts) > 0 {
		t.Fatalf("answer %+v, runs %q", ans, runs(steps))
	}
	if n := len(restoresOf(steps)); n != 1 {
		t.Fatalf("restores %d", n)
	}
}

// AC-03, CUJ-07: the derived edits come before the entries of post_command when nothing blocks: the formatter runs
// before the notice, and nothing is put back.
func TestWatchOrder(t *testing.T) {
	yaml := "version: 1\nguardrails:\n  format_on_edit:\n    - { path: \"*.go\", run: \"fmt {path}\" }\n" +
		"on:\n  post_command:\n    - action: { notify: \"command done\" }\n"
	ev := command(t, yaml, workflow.PostCommand, "sed -i s/a/b/ a.go", "toolu_1")
	f := facts{branch: "main", head: "c1", hashes: []string{"new", "new2"}, trees: []string{"a.go"},
		runOut: "ok", state: stateOf(snapshotLine("toolu_1", "old"))}
	ans, steps, out := wholeCall(t, ev, f)
	if got := runs(steps); len(got) != 1 || !slices.Equal(got[0], []string{"fmt", "a.go"}) {
		t.Fatalf("runs %q", got)
	}
	if ans.Block || len(restoresOf(steps)) > 0 || !slices.Contains(ans.Warnings, "command done") {
		t.Fatalf("answer %+v", ans)
	}
	var order []string
	for _, e := range appended(steps) {
		if e.Kind == kindDecision && e.Action == workflow.VerbRun {
			order = append(order, "run")
		}
		if e.Kind == kindObserved && e.Outcome == state.OutcomeNotified {
			order = append(order, "notice")
		}
	}
	if len(order) == 0 || order[0] != "run" {
		t.Fatalf("order %q, last %+v", order, out.Answer)
	}
}

// AC-04, CUJ-03: a protected path a command changed is put back and refused with the same format as any block, logged
// as a denial of guardrails.protected_files, and the entries of post_command do not run.
func TestWatchProtectedAsEntry(t *testing.T) {
	yaml := "version: 1\nguardrails:\n  protected_files: [.env]\non:\n  post_command:\n    - action: { notify: \"command done\" }\n"
	ev := command(t, yaml, workflow.PostCommand, "python -c x", "toolu_1")
	f := facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{".env"},
		state: stateOf(snapshotLine("toolu_1", "old"))}
	ans, steps, _ := wholeCall(t, ev, f)
	lit2 := ".env is protected in polix.yaml: only a person changes it. A command changed .env and polix put it back."
	if !ans.Block || !slices.Equal(ans.Reasons, []string{lit2}) || slices.Contains(ans.Warnings, "command done") {
		t.Fatalf("answer %+v", ans)
	}
	if d := decided(steps, "deny"); len(d) != 1 || d[0].Action != protectedFilesShortcut || d[0].Reason != lit2 {
		t.Fatalf("denials %+v", d)
	}
}

// AC-05, CUJ-05: a removed path gets a derived pre_edit, and a block recreates it from the snapshot; a removal no rule
// blocks never gets a post_edit; a removed protected path is put back too.
func TestWatchRemovedBlock(t *testing.T) {
	ev := command(t, blockYAML, workflow.PostCommand, "rm a.go", "toolu_1")
	f := facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"a.go"}, removed: []string{"a.go"},
		state: stateOf(snapshotLine("toolu_1", "old"))}
	ans, steps, _ := wholeCall(t, ev, f)
	lit1 := "a.go needs /polix:grill-me first. A command changed a.go and polix put it back."
	if r := restoresOf(steps); !ans.Block || !slices.Equal(ans.Reasons, []string{lit1}) || len(r) != 1 ||
		!slices.Equal(r[0].Restore, []string{"a.go"}) {
		t.Fatalf("answer %+v, restores %+v", ans, restoresOf(steps))
	}

	yaml := "version: 1\non:\n  post_edit:\n    - action: { inject: { text: \"edited {path}\", always: true } }\n"
	out, _, _ := wholeCall(t, command(t, yaml, workflow.PostCommand, "rm b.md", "toolu_1"),
		facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"b.md"}, removed: []string{"b.md"},
			state: stateOf(snapshotLine("toolu_1", "old"))})
	if out.Block || len(out.Contexts) > 0 {
		t.Fatalf("a removal ran a post_edit: %+v", out)
	}

	env := "version: 1\nguardrails:\n  protected_files: [.env]\n"
	ans, steps, _ = wholeCall(t, command(t, env, workflow.PostCommand, "rm .env", "toolu_1"),
		facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{".env"}, removed: []string{".env"},
			state: stateOf(snapshotLine("toolu_1", "old"))})
	if r := restoresOf(steps); !ans.Block || len(r) != 1 || !slices.Equal(r[0].Restore, []string{".env"}) ||
		!strings.HasPrefix(ans.Reasons[0], ".env is protected in polix.yaml: only a person changes it. A command changed") {
		t.Fatalf("answer %+v, restores %+v", ans, restoresOf(steps))
	}
}

// FND-11: a block with once on a pre_edit a command made refuses the first command and observes a `blocked` line on the
// content the command left, so the same command, repeated on that content, is let through and logs the skip.
func TestWatchDerivedBlockOnce(t *testing.T) {
	yaml := "version: 1\non:\n  pre_edit:\n    - when: { path: \"docs/*.md\" }\n" +
		"      action: { block: { message: \"{path} needs a review.\", once: true } }\n"
	f := facts{branch: "main", head: "c1", hashes: []string{"new"}, trees: []string{"docs/old.md"},
		removed: []string{"docs/old.md"}, state: stateOf(snapshotLine("toolu_1", "old"))}
	ans, steps, _ := wholeCall(t, command(t, yaml, workflow.PostCommand, "rm docs/old.md", "toolu_1"), f)
	want := "docs/old.md needs a review. A command changed docs/old.md and polix put it back."
	blocked := asked2(observed(steps), state.OutcomeBlocked)
	if !ans.Block || !slices.Equal(ans.Reasons, []string{want}) || len(blocked) != 1 || blocked[0].Hash != "new" ||
		blocked[0].Line != 4 {
		t.Fatalf("first command: answer %+v, blocked %+v", ans, blocked)
	}

	st := logged(t, stateOf(snapshotLine("toolu_1", "old")), steps)
	st, err := st.Append(snapshotLine("toolu_2", "old").record())
	if err != nil {
		t.Fatal(err)
	}
	f.state = st
	ans, steps, _ = wholeCall(t, command(t, yaml, workflow.PostCommand, "rm docs/old.md", "toolu_2"), f)
	if skips := decided(steps, "skip"); ans.Block || len(restoresOf(steps)) > 0 || len(skips) != 1 ||
		skips[0].Action != workflow.VerbBlock {
		t.Fatalf("second command: answer %+v, restores %+v, skips %+v", ans, restoresOf(steps), skips)
	}
}

// FND-18: a block with once on a pre_edit a command made, over two paths the same entry matches, observes the same
// content hash for both, the one the command left before any restore, so the same command, repeated, is let through
// on both paths instead of being refused for good.
func TestWatchDerivedBlockOnceTwoPaths(t *testing.T) {
	yaml := "version: 1\non:\n  pre_edit:\n    - when: { path: \"docs/*.md\" }\n" +
		"      action: { block: { message: \"{path} needs a review.\", once: true } }\n"
	f := facts{branch: "main", head: "c1", hashes: []string{"new", "after-a", "after-b"},
		trees: []string{"docs/a.md", "docs/b.md"}, state: stateOf(snapshotLine("toolu_1", "old"))}
	line := "sed -i s/a/b/ docs/a.md docs/b.md"
	ans, steps, _ := wholeCall(t, command(t, yaml, workflow.PostCommand, line, "toolu_1"), f)
	blocked := asked2(observed(steps), state.OutcomeBlocked)
	if !ans.Block || len(ans.Reasons) != 2 || len(restoresOf(steps)) != 2 || len(blocked) != 2 ||
		blocked[0].Hash != "new" || blocked[1].Hash != "new" {
		t.Fatalf("first command: answer %+v, restores %+v, blocked %+v", ans, restoresOf(steps), blocked)
	}

	st, err := logged(t, stateOf(snapshotLine("toolu_1", "old")), steps).Append(snapshotLine("toolu_2", "old").record())
	if err != nil {
		t.Fatal(err)
	}
	f.state = st
	ans, steps, _ = wholeCall(t, command(t, yaml, workflow.PostCommand, line, "toolu_2"), f)
	if skips := decided(steps, "skip"); ans.Block || len(restoresOf(steps)) > 0 || len(skips) != 2 {
		t.Fatalf("second command: answer %+v, restores %+v, skips %+v", ans, restoresOf(steps), skips)
	}
}

// FND-17, FND-26: a path a command turned into a symbolic link, inside the repository, pointing outside it or
// dangling (its target not created yet, which the real path alone takes for a file), gets no derived post_edit, so the
// formatter never writes through the link; a regular file does. The entry itself decides, not the real path.
func TestWatchDerivedLinkNoPostEdit(t *testing.T) {
	yaml := "version: 1\nguardrails:\n  format_on_edit:\n    - { path: \"*.md\", run: \"fmt {path}\" }\n"
	root := filepath.FromSlash("/repo")
	link := filepath.Join(root, "docs", "README.md")
	for name, f := range map[string]facts{
		"outside":  {reals: map[string]string{link: filepath.FromSlash("/shared/README.md")}},
		"inside":   {reals: map[string]string{link: filepath.Join(root, "docs", "real.md")}},
		"dangling": {},
		"loop":     {},
	} {
		f.symlinks = map[string]bool{link: true}
		f.branch, f.head, f.hashes, f.trees = "main", "c1", []string{"new", "new2"}, []string{"docs/README.md"}
		f.state = stateOf(snapshotLine("toolu_1", "old"))
		ans, steps, _ := wholeCall(t, command(t, yaml, workflow.PostCommand, "ln -s x docs/README.md", "toolu_1"), f)
		if len(runs(steps)) > 0 || ans.Block {
			t.Fatalf("%s: the formatter ran on a link: answer %+v, runs %q", name, ans, runs(steps))
		}
	}
	f := facts{branch: "main", head: "c1", hashes: []string{"new", "new2"}, trees: []string{"docs/README.md"},
		state: stateOf(snapshotLine("toolu_1", "old"))}
	_, steps, _ := wholeCall(t, command(t, yaml, workflow.PostCommand, "echo x > docs/README.md", "toolu_1"), f)
	if got := runs(steps); len(got) != 1 || !slices.Equal(got[0], []string{"fmt", "docs/README.md"}) {
		t.Fatalf("regular file: runs %q", got)
	}
}

// asked2 returns the observations of entries with outcome.
func asked2(entries []entry, outcome string) []entry {
	var out []entry
	for _, e := range entries {
		if e.Outcome == outcome {
			out = append(out, e)
		}
	}
	return out
}
