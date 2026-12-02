package adapters

import (
	"slices"
	"strings"
	"testing"

	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// An item of protected_files is a path glob or a map of path and reason, mixed in one list in file order; an empty
// reason is no reason.
func TestProtectedFilesForms(t *testing.T) {
	src := "version: 1\nguardrails:\n  protected_files:\n    - AGENTS.md\n" +
		"    - { path: \"internal/platform/**\", reason: \" Ask your human. \" }\n" +
		"    - path: /CLAUDE.md\n      reason: \"\"\n"
	wf, err := parse(t, src, "dev")
	if err != nil {
		t.Fatal(err)
	}
	want := []workflow.ProtectedFile{{Glob: "AGENTS.md"}, {Glob: "internal/platform/**", Reason: "Ask your human."},
		{Glob: "/CLAUDE.md"}}
	if !slices.Equal(wf.ProtectedFiles, want) {
		t.Fatalf("protected files: %+v", wf.ProtectedFiles)
	}
}

// A map whose path is a list protects each of its globs, in order, each with the reason of the map.
func TestProtectedFilesPathList(t *testing.T) {
	src := "version: 1\nguardrails:\n  protected_files:\n    - .env\n" +
		"    - path: [\"internal/platform/**\", AGENTS.md]\n      reason: Ask your human.\n" +
		"    - { path: [CLAUDE.md] }\n"
	wf, err := parse(t, src, "dev")
	if err != nil {
		t.Fatal(err)
	}
	want := []workflow.ProtectedFile{{Glob: ".env"}, {Glob: "internal/platform/**", Reason: "Ask your human."},
		{Glob: "AGENTS.md", Reason: "Ask your human."}, {Glob: "CLAUDE.md"}}
	if !slices.Equal(wf.ProtectedFiles, want) {
		t.Fatalf("protected files: %+v", wf.ProtectedFiles)
	}
}

// A map whose path lists several globs reports each of its problems once, at the line of its item; an alias in the
// list is the text of its anchor.
func TestProtectedFilesPathListOnce(t *testing.T) {
	cases := map[string]string{
		"    - { path: [a, b], why: x }\n":      `polix.yaml:4: unknown key "why" in guardrails.protected_files (path, reason)`,
		"    - { path: [a, b], reason: [x] }\n": "polix.yaml:4: guardrails.protected_files: reason must be a text",
		"    - { path: [\"\", a, \"\"] }\n":     "polix.yaml:4: guardrails.protected_files: a path glob cannot be empty",
	}
	for item, want := range cases {
		_, err := parse(t, "version: 1\nguardrails:\n  protected_files:\n"+item, "dev")
		if err == nil || strings.Count(err.Error(), want) != 1 {
			t.Errorf("%q:\ngot  %v\nwant once %s", item, err, want)
		}
	}
	src := "version: 1\nguardrails:\n  protected_branches: [&a AGENTS.md]\n  protected_files:\n" +
		"    - { path: [*a, b.md], reason: x }\n"
	wf, err := parse(t, src, "dev")
	if err != nil {
		t.Fatal(err)
	}
	want := []workflow.ProtectedFile{{Glob: "AGENTS.md", Reason: "x"}, {Glob: "b.md", Reason: "x"}}
	if !slices.Equal(wf.ProtectedFiles, want) {
		t.Fatalf("alias: %+v", wf.ProtectedFiles)
	}
}

// The values of a map of protected_files are checked like those of forbidden_commands, each at the line of its item.
func TestProtectedFilesProblems(t *testing.T) {
	cases := map[string]string{
		"    - { reason: x }\n":            "polix.yaml:4: guardrails.protected_files: an item needs a path",
		"    - { path: \" \" }\n":          "polix.yaml:4: guardrails.protected_files: an item needs a path",
		"    - { path: a, why: x }\n":      `polix.yaml:4: unknown key "why" in guardrails.protected_files (path, reason)`,
		"    - { path: { a: b } }\n":       "polix.yaml:4: guardrails.protected_files: path must be a text or a list of texts",
		"    - { path: [a, [b]] }\n":       "polix.yaml:4: guardrails.protected_files: path must be a text or a list of texts",
		"    - { path: [] }\n":             "polix.yaml:4: guardrails.protected_files: an item needs a path",
		"    - { path: [\"\", a] }\n":      "polix.yaml:4: guardrails.protected_files: a path glob cannot be empty",
		"    - { path: a, reason: [x] }\n": "polix.yaml:4: guardrails.protected_files: reason must be a text",
	}
	for item, want := range cases {
		_, err := parse(t, "version: 1\nguardrails:\n  protected_files:\n"+item, "dev")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q:\ngot  %v\nwant %s", item, err, want)
		}
	}
}
