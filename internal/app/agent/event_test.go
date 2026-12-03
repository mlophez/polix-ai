package agent

import (
	"path/filepath"
	"testing"

	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// Locate places the path of an edit in the repository, or outside it.
func TestEventLocate(t *testing.T) {
	ev := Event{Name: workflow.PreEdit, Agent: Claude}
	if got := ev.Locate("src/a.go", true); got.Path != "src/a.go" || got.Outside {
		t.Fatalf("inside: %+v", got)
	}
	if got := ev.Locate("../x", false); got.Path != "" || !got.Outside {
		t.Fatalf("outside: %+v", got)
	}
	native := Event{Name: workflow.PostEdit, Agent: Claude, AbsPath: "/my repo/./src//a.go"}
	if got, want := native.Locate("src/a.go", true).AbsPath, filepath.Clean(filepath.FromSlash("/my repo/./src//a.go")); got != want {
		t.Fatalf("AbsPath %q, want its native cleaned form %q", got, want)
	}
	if !ev.Edits() || (Event{Name: workflow.Stop}).Edits() {
		t.Fatal("Edits")
	}
}

// An event needs a neutral name and its agent; the old names of the start and the stop of a turn are not ones.
func TestEventValid(t *testing.T) {
	if err := (Event{Name: workflow.Stop, Agent: Claude}).Valid(); err != nil {
		t.Fatal(err)
	}
	if (Event{Name: "Stop", Agent: Claude}).Valid() == nil || (Event{Name: workflow.Stop}).Valid() == nil ||
		(Event{Name: "turn_stop", Agent: Claude}).Valid() == nil ||
		(Event{Name: "session_start", Agent: Claude}).Valid() == nil {
		t.Fatal("a native name, an old name or no agent is valid")
	}
}

// Only an edit with its path is derived from a command.
func TestEventValidByCommand(t *testing.T) {
	for _, name := range []string{workflow.PreEdit, workflow.PostEdit} {
		if err := (Event{Name: name, Agent: Claude, Path: "a.go", ByCommand: true, ToolUse: "toolu_1"}).Valid(); err != nil {
			t.Errorf("%s by a command: %v", name, err)
		}
	}
	for _, ev := range []Event{
		{Name: workflow.PostCommand, Agent: Claude, Command: "ls", ByCommand: true},
		{Name: workflow.PreEdit, Agent: Claude, ByCommand: true},
	} {
		if ev.Valid() == nil {
			t.Errorf("%+v is valid", ev)
		}
	}
}

// FND-24: the epoch of the content a command left is never negative.
func TestEventValidDerivedLeft(t *testing.T) {
	derived := Event{Name: workflow.PreEdit, Agent: Claude, Path: "a.go", ByCommand: true, Left: 2, CommandKey: "toolu_1"}
	if err := derived.Valid(); err != nil {
		t.Fatalf("a derived pre_edit: %v", err)
	}
	derived.Left = -1
	if derived.Valid() == nil {
		t.Fatal("a negative epoch is valid")
	}
}

// AC-01: an event skill needs the name of its skill, and only it carries one.
func TestEventValidSkill(t *testing.T) {
	if err := (Event{Name: workflow.Skill, Agent: Claude, Skill: "polix:spec"}).Valid(); err != nil {
		t.Fatalf("a skill with its name: %v", err)
	}
	for _, ev := range []Event{
		{Name: workflow.Skill, Agent: Claude},
		{Name: workflow.Skill, Agent: Claude, Skill: "  "},
		{Name: workflow.Prompt, Agent: Claude, Skill: "polix:spec"},
		{Name: workflow.PreCommand, Agent: Claude, Command: "ls", Skill: "polix:spec"},
	} {
		if ev.Valid() == nil {
			t.Errorf("%+v is valid", ev)
		}
	}
}
