package workflow

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The decoding of polix.yaml and its cases, the files that use every shortcut included, are tested in
// internal/app/workflow/adapters; these tests build the section as written.

// shortcutsSummary describes an entry for the tests: its origin, line, conditions and action.
func shortcutsSummary(e Entry) string {
	action := ""
	switch {
	case e.Action.Block != nil:
		action = "block " + fmt.Sprintf("%q", e.Action.Block.Message)
	case e.Action.Run != nil:
		action = fmt.Sprintf("run %q %q", e.Action.Run.Command, e.Action.Run.Message)
	case e.Action.Notify != nil:
		action = fmt.Sprintf("notify %q always=%v", e.Action.Notify.Message, e.Action.Notify.Always)
	}
	return fmt.Sprintf("%s line=%d when=%v %s", e.From, e.Line, e.When, action)
}

// The notify of check_on_stop while subagents run, as the tests expect it after the when of its entry.
const waitNotice = `notify "check_on_stop waits for the subagents still running: its checks run on the next stop after they end." always=true`

// An item of check_on_stop that waits runs only when no subagent is running, and the items that wait add one notify,
// last on stop after the entries written in on, while subagents run, on the globs of all of them; an item that does
// not wait expands as before and adds none; a waiting item without changed leaves the notify without changed.
func TestGuardrailsExpandWaits(t *testing.T) {
	cases := []struct {
		name   string
		items  []GuardrailCheck
		runs   []string
		notice string
	}{
		{"waits", []GuardrailCheck{
			{Run: []string{"go", "test", "./..."}, Scope: []any{"*.go", "go.mod"}, Waits: true, Line: 4},
			{Run: []string{"just", "lint"}, Scope: "*.go", Waits: true, Line: 6},
			{Run: []string{"x"}, Waits: true, Line: 7, Problems: []string{"guardrails.check_on_stop: message must be a text"}},
		}, []string{
			`guardrails.check_on_stop line=4 when=map[agents_are_running:false changed:[*.go go.mod]] run ["go" "test" "./..."] ""`,
			`guardrails.check_on_stop line=6 when=map[agents_are_running:false changed:*.go] run ["just" "lint"] ""`,
		}, `guardrails.check_on_stop line=4 when=map[agents_are_running:true changed:[*.go go.mod]] ` + waitNotice},
		{"does not wait", []GuardrailCheck{{Run: []string{"go", "test"}, Scope: "*.go", Line: 4}}, []string{
			`guardrails.check_on_stop line=4 when=map[changed:*.go] run ["go" "test"] ""`,
		}, ""},
		{"one waits without changed", []GuardrailCheck{
			{Run: []string{"go", "test"}, Scope: "*.go", Line: 4},
			{Run: []string{"go", "vet"}, Scope: "*.go", Waits: true, Line: 5},
			{Run: []string{"just", "lint"}, Waits: true, Line: 6},
		}, []string{
			`guardrails.check_on_stop line=4 when=map[changed:*.go] run ["go" "test"] ""`,
			`guardrails.check_on_stop line=5 when=map[agents_are_running:false changed:*.go] run ["go" "vet"] ""`,
			`guardrails.check_on_stop line=6 when=map[agents_are_running:false] run ["just" "lint"] ""`,
		}, `guardrails.check_on_stop line=5 when=map[agents_are_running:true] ` + waitNotice},
	}
	for _, c := range cases {
		on := Guardrails{CheckOnStop: c.items}.Expand(map[string][]Entry{Stop: {{Action: Action{Block: &Block{
			Message: "regular"}}, Line: 30}}}, DefaultRulesPath)
		var got []string
		for _, e := range on[Stop] {
			got = append(got, shortcutsSummary(e))
			if err := e.Valid(); err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
		}
		want := append(slices.Clone(c.runs), ` line=30 when=map[] block "regular"`)
		if c.notice != "" {
			want = append(want, c.notice)
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s:\n%s\nwant:\n%s", c.name, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}

// protected_branches, format_on_edit and check_on_stop expand into entries before those written in on, in file
// order and with the line of their item; an empty name or an item with problems expands into nothing, and without
// them on stays as it is.
func TestGuardrailsExpand(t *testing.T) {
	written := map[string][]Entry{PreCommit: {{Action: Action{Block: &Block{Message: "regular"}}, Line: 25}}}
	g := Guardrails{
		ProtectedBranches: []GuardrailItem{{Text: "", Line: 10}, {Text: "main", Line: 11}, {Text: "release/*", Line: 12}},
		FormatOnEdit: []GuardrailCheck{{Run: []string{"gofmt", "-w", "{path}"}, Scope: "*.go", Line: 13},
			{Run: []string{"x"}, Line: 14, Problems: []string{"guardrails.format_on_edit: message must be a text"}},
			{Run: []string{"prettier"}, Message: "Format failed", Line: 15}},
		CheckOnStop: []GuardrailCheck{{Run: []string{"go", "test", "./..."}, Scope: []any{"*.go"}, Waits: true,
			Line: 18}},
	}
	want := map[string][]string{
		PreCommit: {
			`guardrails.protected_branches line=11 when=map[branch:^(?:main|release/.*)$] block "{branch} is protected in polix.yaml: create a branch for this change and commit there."`,
			` line=25 when=map[] block "regular"`,
		},
		PostEdit: {
			`guardrails.format_on_edit line=13 when=map[path:*.go] run ["gofmt" "-w" "{path}"] ""`,
			`guardrails.format_on_edit line=15 when=map[] run ["prettier"] "Format failed"`,
		},
		Stop: {
			`guardrails.check_on_stop line=18 when=map[agents_are_running:false changed:[*.go]] run ["go" "test" "./..."] ""`,
			`guardrails.check_on_stop line=18 when=map[agents_are_running:true changed:[*.go]] ` + waitNotice,
		},
	}
	on := g.Expand(written, DefaultRulesPath)
	if len(on) != len(want) || len(written[PreCommit]) != 1 {
		t.Fatalf("events: %v; written %v", on, written)
	}
	for ev, entries := range want {
		got := make([]string, len(on[ev]))
		for i, e := range on[ev] {
			got[i] = shortcutsSummary(e)
		}
		if strings.Join(got, "\n") != strings.Join(entries, "\n") {
			t.Errorf("%s:\n%s\nwant:\n%s", ev, strings.Join(got, "\n"), strings.Join(entries, "\n"))
		}
	}
	if got := (Guardrails{}).Expand(written, DefaultRulesPath); len(got) != 1 || len(got[PreCommit]) != 1 {
		t.Fatalf("no shortcuts: %v", got)
	}
}

// AC-04: each valid item of protected_files expands into a block entry of pre_edit, one per item in file order, first
// before the entries written in on, with the message of its reason or the default one, at the line of its item and
// from guardrails.protected_files; an item with problems or an empty glob expands into nothing.
func TestExpandProtectedFiles(t *testing.T) {
	written := map[string][]Entry{PreEdit: {{Action: Action{Block: &Block{Message: "regular"}}, Line: 25}}}
	g := Guardrails{
		ProtectedFiles: []GuardrailItem{{Text: ".env", Line: 3}, {Text: " ", Line: 4},
			{Text: "ai/rules/**", Line: 5, Reason: "Only the team changes the rules."},
			{Line: 6, Problems: []string{"guardrails.protected_files: an item needs a path"}}},
		ProtectedBranches: []GuardrailItem{{Text: "main", Line: 9}},
	}
	want := []string{
		`guardrails.protected_files line=3 when=map[path:.env] block "{path} is protected in polix.yaml: only a person changes it."`,
		`guardrails.protected_files line=5 when=map[path:ai/rules/**] block "{path} is protected in polix.yaml: Only the team changes the rules."`,
		` line=25 when=map[] block "regular"`,
	}
	on := g.Expand(written, DefaultRulesPath)
	got := make([]string, len(on[PreEdit]))
	for i, e := range on[PreEdit] {
		got[i] = shortcutsSummary(e)
		if e.Valid() != nil {
			t.Errorf("entry %d is not valid: %v", i, e.Valid())
		}
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") || len(written[PreEdit]) != 1 {
		t.Fatalf("pre_edit:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(on[PreCommit]) != 1 {
		t.Errorf("protected_branches still expands: %v", on[PreCommit])
	}
}

// CUJ-10, AC-07: an item of check_on_stop with also_on_save true expands on stop, with agents_are_running false when
// it waits, and also on githooks.pre_commit, after the entries of check_on_save and before those written there,
// without agents_are_running, with its command, changed and message, both from guardrails.check_on_stop at the line
// of the item; an item without it, or with problems, expands on stop only.
func TestAlsoOnSaveExpand(t *testing.T) {
	g := Guardrails{
		CheckOnStop: []GuardrailCheck{
			{Run: []string{"go", "vet", "./..."}, Scope: "*.go", Message: "Fix go vet", Waits: true, AlsoOnSave: true,
				Line: 4},
			{Run: []string{"just", "lint"}, Waits: true, Line: 8},
			{Run: []string{"x"}, AlsoOnSave: true, Line: 9, Problems: []string{"guardrails.check_on_stop: message must be a text"}},
		},
		CheckOnSave: []GuardrailCheck{{Run: []string{"go", "test", "./..."}, Line: 12}},
	}
	written := map[string][]Entry{PreCommit: {{Action: Action{Block: &Block{Message: "no"}}, Line: 20}}}
	w := Workflow{Version: 1, Githooks: written}.Guard(g)
	stop := []string{
		`guardrails.check_on_stop line=4 when=map[agents_are_running:false changed:*.go] run ["go" "vet" "./..."] "Fix go vet"`,
		`guardrails.check_on_stop line=8 when=map[agents_are_running:false] run ["just" "lint"] ""`,
	}
	if got := summaries(w.On[Stop]); len(got) != 3 || !slices.Equal(got[:2], stop) {
		t.Errorf("stop:\n%q", got)
	}
	save := []string{
		`guardrails.check_on_save line=12 when=map[] run ["go" "test" "./..."] ""`,
		`guardrails.check_on_stop line=4 when=map[changed:*.go] run ["go" "vet" "./..."] "Fix go vet"`,
		` line=20 when=map[] block "no"`,
	}
	if got := summaries(w.Githooks[PreCommit]); !slices.Equal(got, save) {
		t.Errorf("githooks.pre_commit:\n%q\nwant:\n%q", got, save)
	}
	if err := w.Valid(); err != nil {
		t.Fatal(err)
	}
	if got := (Guardrails{CheckOnStop: g.CheckOnStop[1:2]}).Githooks(nil); got != nil {
		t.Errorf("without also_on_save: %v", got)
	}
}

// protected_files and forbidden_commands are protections: the globs that are not empty and the items without
// problems, in file order.
func TestGuardrailsProtections(t *testing.T) {
	g := Guardrails{
		ProtectedFiles: []GuardrailItem{{Text: ".env", Line: 3}, {Text: " ", Line: 4},
			{Text: "ai/rules/**", Line: 5, Reason: "Only the team changes the rules."},
			{Line: 6, Problems: []string{"guardrails.protected_files: an item needs a path"}}},
		ForbiddenCommands: []GuardrailForbidden{{Pattern: "rm -rf /*", Line: 7},
			{Pattern: "a", Line: 8, Problems: []string{"guardrails.forbidden_commands: reason must be a text"}},
			{Pattern: "git push --force*", Reason: "Force pushes rewrite the history of others.", Line: 9}},
	}
	wantFiles := []ProtectedFile{{Glob: ".env"}, {Glob: "ai/rules/**", Reason: "Only the team changes the rules."}}
	if got := g.Protected(); !slices.Equal(got, wantFiles) {
		t.Errorf("protected files: %+v", got)
	}
	want := []ForbiddenCommand{{Pattern: "rm -rf /*", Line: 7},
		{Pattern: "git push --force*", Reason: "Force pushes rewrite the history of others.", Line: 9}}
	if got := g.Forbidden(); !slices.Equal(got, want) {
		t.Errorf("forbidden commands: %+v", got)
	}
	if (Guardrails{}).Protected() != nil || (Guardrails{}).Forbidden() != nil {
		t.Fatal("no protections")
	}
}

// The problems of the items come at their lines with those of the workflow, in the order of the file; without them
// there are none, whatever the workflow.
func TestGuardrailsProblems(t *testing.T) {
	g := Guardrails{
		ProtectedFiles:    []GuardrailItem{{Text: "", Line: 3}},
		ForbiddenCommands: []GuardrailForbidden{{Line: 7, Problems: []string{"guardrails.forbidden_commands: an item needs a pattern"}}},
		ProtectedBranches: []GuardrailItem{{Text: "main", Line: 8}, {Text: "", Line: 9}},
		CheckOnStop:       []GuardrailCheck{{Line: 5, Problems: []string{"guardrails.check_on_stop: an item needs run"}}},
	}
	w := Workflow{Version: 2, On: map[string][]Entry{PreEdit: {{Line: 6, Keys: []string{"blok"}}}}}
	want := []string{
		"polix.yaml: version must be 1, got 2",
		"polix.yaml:3: guardrails.protected_files: a path glob cannot be empty",
		"polix.yaml:5: guardrails.check_on_stop: an item needs run",
		`polix.yaml:6: unknown key "blok" (when, unless, action)`,
		"polix.yaml:6: the entry needs an action with one of run, inject, block, notify, warn",
		"polix.yaml:7: guardrails.forbidden_commands: an item needs a pattern",
		"polix.yaml:9: guardrails.protected_branches: a branch name cannot be empty",
	}
	if got := g.Problems(w); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got := (Guardrails{ProtectedFiles: []GuardrailItem{{Text: ".env", Line: 3}}}).Problems(w); got != nil {
		t.Fatalf("no problems of the shortcuts: %q", got)
	}
}

// An item is valid without problems: a text that is not empty, a pattern, a command to run.
func TestGuardrailsValid(t *testing.T) {
	valid := Guardrails{ProtectedFiles: []GuardrailItem{{Text: ".env", Line: 3}},
		ForbiddenCommands: []GuardrailForbidden{{Pattern: "rm -rf /*", Line: 4}},
		FormatOnEdit:      []GuardrailCheck{{Run: []string{"gofmt"}, Line: 5}}}
	if err := valid.Valid(); err != nil {
		t.Fatal(err)
	}
	for name, g := range map[string]Guardrails{
		"empty glob":     {ProtectedFiles: []GuardrailItem{{Text: " ", Line: 3}}},
		"empty branch":   {ProtectedBranches: []GuardrailItem{{Line: 3}}},
		"no pattern":     {ForbiddenCommands: []GuardrailForbidden{{Line: 4}}},
		"item problems":  {ForbiddenCommands: []GuardrailForbidden{{Pattern: "a", Problems: []string{"x"}}}},
		"no run":         {CheckOnStop: []GuardrailCheck{{Line: 5}}},
		"check problems": {FormatOnEdit: []GuardrailCheck{{Run: []string{"x"}, Problems: []string{"x"}}}},
	} {
		if g.Valid() == nil {
			t.Errorf("%s: valid", name)
		}
	}
}

// The name of a protected branch is literal but for `*`, which matches any text, and the expression is anchored.
func TestShortcutsBranchExpr(t *testing.T) {
	g := Guardrails{ProtectedBranches: []GuardrailItem{{Text: "main", Line: 3}, {Text: "release/*", Line: 4},
		{Text: "v1.0", Line: 5}}}
	if got, line := g.branchExpr(); got != `^(?:main|release/.*|v1\.0)$` || line != 3 {
		t.Fatal(got, line)
	}
}

// AC-03 of plan 006: each item of forbidden_skills without problems expands into a block first on skill, before the
// entries written there, in file order, with the condition skill on its pattern, its reason or the default message,
// the line of its item and the origin guardrails.forbidden_skills.
func TestExpandForbiddenSkills(t *testing.T) {
	written := map[string][]Entry{Skill: {{Action: Action{Block: &Block{Message: "regular"}}, Line: 25}}}
	g := Guardrails{ForbiddenSkills: []GuardrailForbidden{
		{Pattern: "engineering:*", Reason: "Use polix:review.", Line: 4},
		{Pattern: "/x", Line: 5, Problems: []string{"guardrails.forbidden_skills: a pattern names a skill without its leading /"}},
		{Pattern: "simplify", Line: 6},
	}}
	want := []string{
		`guardrails.forbidden_skills line=4 when=map[skill:engineering:*] block "Use polix:review."`,
		`guardrails.forbidden_skills line=6 when=map[skill:simplify] block "The skill {skill} is forbidden by polix.yaml."`,
		` line=25 when=map[] block "regular"`,
	}
	on := g.Expand(written, DefaultRulesPath)
	got := make([]string, len(on[Skill]))
	for i, e := range on[Skill] {
		got[i] = shortcutsSummary(e)
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, e := range on[Skill][:2] {
		if err := e.Valid(); err != nil {
			t.Fatalf("entry at line %d: %v", e.Line, err)
		}
	}
}

// CUJ-05 and AC-05 of plan 006: the problems of the items of forbidden_skills are reported at their lines, the
// section is not valid, and a wrong item expands into no entry.
func TestProblemsForbiddenSkills(t *testing.T) {
	g := Guardrails{ForbiddenSkills: []GuardrailForbidden{
		{Line: 4, Problems: []string{"guardrails.forbidden_skills: an item needs a pattern"}},
		{Line: 5, Problems: []string{"guardrails.forbidden_skills: pattern must be a text"}},
		{Pattern: "/simplify", Line: 6,
			Problems: []string{"guardrails.forbidden_skills: a pattern names a skill without its leading /"}},
	}}
	want := []string{
		"polix.yaml:4: guardrails.forbidden_skills: an item needs a pattern",
		"polix.yaml:5: guardrails.forbidden_skills: pattern must be a text",
		"polix.yaml:6: guardrails.forbidden_skills: a pattern names a skill without its leading /",
	}
	if got := g.Problems(Workflow{Version: 1}); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if g.Valid() == nil {
		t.Fatal("valid with wrong items")
	}
	if (Guardrails{ForbiddenSkills: []GuardrailForbidden{{Pattern: " ", Line: 4}}}).Valid() == nil {
		t.Fatal("valid with a blank pattern")
	}
	if on := g.Expand(nil, DefaultRulesPath); len(on[Skill]) != 0 {
		t.Fatalf("a wrong item expanded: %v", on[Skill])
	}
}

// FND-01 of the review: the domain itself reports an item of forbidden_skills with a blank pattern or a leading /,
// without problems of the decoding, at its line, and expands it into no entry.
func TestProblemsForbiddenSkillsDomain(t *testing.T) {
	g := Guardrails{ForbiddenSkills: []GuardrailForbidden{{Pattern: " ", Line: 4}, {Pattern: "/simplify", Line: 5}}}
	want := []string{
		"polix.yaml:4: guardrails.forbidden_skills: an item needs a pattern",
		"polix.yaml:5: guardrails.forbidden_skills: a pattern names a skill without its leading /",
	}
	if got := g.Problems(Workflow{Version: 1}); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if on := g.Expand(nil, DefaultRulesPath); len(on[Skill]) != 0 {
		t.Fatalf("a wrong item expanded: %v", on[Skill])
	}
}
