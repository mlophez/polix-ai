package agent

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// Event is what a hook call turns into: the same shape for every agent.
type Event struct {
	Name    string // a neutral event of the workflow package
	Agent   string // claude, codex
	Session string
	Actor   string // ActorSession or the subagent type
	// AgentID is the id the agent gives the subagent that acts, so two subagents of one type are told apart; empty
	// for the main session and when the agent gives none.
	AgentID string
	// Source is why a start happened as the agent gives it (startup, resume, clear, compact): only on start, empty
	// when the agent gives none.
	Source   string
	Path     string // pre_edit and post_edit: repository relative, slash separated, once located
	AbsPath  string // pre_edit and post_edit: the path as the agent gave it, absolute from the cwd when relative
	Outside  bool   // the edited path is outside the repository
	Command  string // pre_command, post_command, pre_commit, post_commit
	ExitCode int    // post_command, post_commit
	// HasExitCode tells that the agent gave ExitCode, so a missing one is told from 0.
	HasExitCode bool
	Prompt      string // prompt
	// Skill is the name of the skill that starts, as the agent gave it, the prefix of its plugin included: only on
	// skill, where it is never blank.
	Skill   string
	Cwd     string
	ToolUse string // the id the agent gives the call of a tool, the same before and after it; empty when it gives none
	// ByCommand is set on a pre_edit or post_edit that polix derived from the effect of a command, not on one of the
	// edit tool: the edit already happened.
	ByCommand bool
	// Snapshot is the tree of the content before the command, on a pre_edit derived from it: where a block puts the
	// path back from.
	Snapshot string
	// Removed tells that the command removed the path, on a pre_edit derived from it: a block recreates it, and no
	// post_edit follows.
	Removed bool
	// BlocksOnly tells that only the block entries of the pre_edit are evaluated, as the command changed more paths
	// than polix evaluates as edits.
	BlocksOnly bool
	// Left is the epoch of the content the command left, on a pre_edit derived from it: the one its blocks with once
	// observe and compare, whatever the restores of the paths before it did to the content.
	Left int
	// CommandKey is the key of the post_command that derived the pre_edit: it tells the observations of the call apart
	// from those of the earlier commands.
	CommandKey string
	// Watched tells that a post_command already had the edits its command made derived, which came before it: only
	// its entries are left to evaluate.
	Watched bool
	// InFlight are the subagents the agent lists as still in flight on stop and subagent_stop (background_tasks of
	// Claude Code), whatever their status, the one that acts included when the agent lists it; InFlightKnown tells
	// that the agent gave the list, so an empty one means that none is.
	InFlight      []Subagent
	InFlightKnown bool
}

// Subagent is a subagent in flight the agent lists on a stop: its id, the AgentID of its events, and its type.
type Subagent struct {
	ID   string
	Type string
}

// ActorSession is the actor of the main session; subagents use their own type (builder, reviewer...).
const ActorSession = "session"

// Valid tells why the event is not one polix evaluates: its name is not a neutral event, it has no agent, it is
// derived from a command without being an edit with its path, it carries what only a derived pre_edit has or says
// watched without being a post_command, it carries the id of a subagent while its actor is the
// main session, a source without being a start, a skill without its name or a name without being a skill, or
// subagents in flight without being a stop, without the list known or with one that is not valid.
func (e Event) Valid() error {
	if !slices.Contains(workflow.Events, e.Name) {
		return fmt.Errorf("unknown event %q", e.Name)
	}
	if e.Agent == "" {
		return errors.New("an event needs its agent")
	}
	if e.ByCommand && (!e.Edits() || e.Path == "") {
		return errors.New("only an edit with its path is derived from a command")
	}
	if err := e.validDerived(); err != nil {
		return err
	}
	if e.AgentID != "" && e.Actor == ActorSession {
		return errors.New("the main session has no agent id")
	}
	if e.Source != "" && e.Name != workflow.Start {
		return errors.New("only a start has a source")
	}
	if (e.Name == workflow.Skill) != (strings.TrimSpace(e.Skill) != "") {
		return errors.New("a skill needs its name, and only a skill has one")
	}
	return e.validInFlight()
}

// validDerived tells why what an event says of the command it derives from is not valid: its snapshot, removal and
// limit come only on a pre_edit made by a command, and only a post_command is watched.
func (e Event) validDerived() error {
	if (e.Snapshot != "" || e.Removed || e.BlocksOnly || e.Left != 0 || e.CommandKey != "") &&
		(!e.ByCommand || e.Name != workflow.PreEdit) {
		return errors.New("only a pre_edit derived from a command has its snapshot, removal, limit and content")
	}
	if e.Watched && e.Name != workflow.PostCommand {
		return errors.New("only a post_command is watched")
	}
	return nil
}

// validInFlight tells why the subagents in flight of the event are not valid: they come on an event other than stop
// and subagent_stop, or without the list known, or one of them is not valid.
func (e Event) validInFlight() error {
	if e.InFlightKnown && e.Name != workflow.Stop && e.Name != workflow.SubagentStop {
		return errors.New("only a stop lists the subagents in flight")
	}
	if len(e.InFlight) > 0 && !e.InFlightKnown {
		return errors.New("subagents in flight need the list known")
	}
	for _, s := range e.InFlight {
		if err := s.Valid(); err != nil {
			return err
		}
	}
	return nil
}

// Valid tells why the subagent in flight is not valid: it has neither id nor type, so nothing can tell it.
func (s Subagent) Valid() error {
	if s.ID == "" && s.Type == "" {
		return errors.New("a subagent in flight needs its id or its type")
	}
	return nil
}

// Made returns the pre_edit with the epoch of the content the command left and the key of the command it derives
// from.
func (e Event) Made(left int, key string) Event {
	e.Left, e.CommandKey = left, key
	return e
}

// Watch returns the post_command with its edits derived already (Watched), so only its entries are left.
func (e Event) Watch() Event {
	e.Watched = true
	return e
}

// Edits reports whether the event is an edit, whose path must be located in the repository.
func (e Event) Edits() bool {
	return e.Name == workflow.PreEdit || e.Name == workflow.PostEdit
}

// Locate returns the event with its path located in the repository: rel, relative to the root, when inside is
// true; outside of it otherwise. Its AbsPath takes the native form of the system, which {abs_path} expands to.
func (e Event) Locate(rel string, inside bool) Event {
	e.Outside = !inside
	if e.AbsPath != "" {
		e.AbsPath = filepath.Clean(filepath.FromSlash(e.AbsPath))
	}
	if inside {
		e.Path = rel
	}
	return e
}
