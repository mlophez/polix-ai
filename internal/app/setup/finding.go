package setup

import (
	"errors"
	"fmt"
	"slices"

	"github.com/mlophez/polix-ai/internal/app/rule"
	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// Finding is one line of the report of polix doctor: its level, the area it is about and what it says. It is
// built with a literal followed by Valid.
type Finding struct {
	Level string // LevelOK, LevelWarn or LevelFail
	// Area is binary, version, path, git, repo, workflow, requirements, rules, hooks, memory, githooks, plugin, codex
	// or state.
	Area    string
	Message string
	Fix     string // what to do about the finding; empty when the message tells no action
}

// Inspection is what polix doctor observed on the machine and in the repository, read and decoded through the
// port: each fact with the error of reading it. Outside a repository the facts of the repository are empty. polix
// config check observes the part about the workflow and the rules. It is built with a literal followed by Valid.
type Inspection struct {
	Setup           Setup  // the home of the user, the root of the repository (empty outside one) and the version
	Exe             string // the running binary
	ExeErr          error  // why the running binary cannot be found
	Latest          string // the latest release, asked or known from the last check; empty when unknown
	LatestErr       error  // why the latest release could not be asked
	Path            string // the polix the PATH runs, its symlinks resolved
	PathErr         error  // why polix is not on the PATH
	SamePath        bool   // whether the polix of the PATH is the running binary
	GitErr          error  // why git is not on the PATH
	RepoErr         error  // why the folder is not inside a repository
	Workflow        workflow.Workflow
	Found           bool             // whether polix.yaml exists
	WorkflowErr     error            // why polix.yaml cannot be read, parsed or is not valid (workflow.InvalidError)
	Requirements    map[string]error // by program the workflow requires, why the PATH does not run it (nil if it does)
	Variables       map[string]bool  // by environment variable the workflow requires, whether it is set (never its value)
	Rules           []rule.Rule
	Invalid         []string             // the problems of the invalid rules (rule.Loaded.Problems)
	RulesErr        error                // why the rules cannot be read
	Missing         map[string]bool      // by check: whether its file does not exist
	Runnable        map[string]error     // by check: why it cannot run as a program (not executable, no interpreter)
	BaseErr         error                // why no base branch of the workflow exists
	ClaudeHooks     map[string]HooksFile // the settings of Claude Code that exist (ClaudeSettingsFiles), by path
	AutoMemoryEnv   string               // the value of AutoMemoryVariable; empty when unset
	CodexHooks      map[string]HooksFile // the hooks files of Codex that exist (CodexHooksFiles), by path
	CodexEnabled    bool                 // whether the configuration of Codex enables the plugin polix
	Plugin          Plugin               // the plugin written in the local marketplace and the one of the binary
	ClaudeInstalled bool                 // whether Claude Code has the plugin polix installed for the user
	ClaudeEnabled   bool                 // whether Claude Code has it enabled
	ClaudeFolder    string               // the folder Claude Code reads it from; empty when it does not say
	ClaudeErr       error                // why Claude Code could not be asked (ErrNoCLI without its CLI)
	SameFolder      bool                 // whether Claude Code reads the plugin from the local marketplace
	StateDir        string               // the folder of the state
	StateErr        error                // why the state cannot be written
	// GitHooks are, by event of git of GitHooks, the hooks git lists for it in the repository; nil when git was not
	// asked, as outside a repository.
	GitHooks map[string][]string
	// DisabledGitHooks are, by event of git of GitHooks, the hooks git lists for it as disabled
	// (hook.<name>.enabled=false), which it does not run, apart from GitHooks; nil when it lists none.
	DisabledGitHooks map[string][]string
	// ListsHooks tells whether git lists the hooks of its configuration: a git older than 2.54 neither lists nor
	// runs them.
	ListsHooks bool
}

// Levels of a finding.
const (
	LevelOK   = "ok"
	LevelWarn = "warn"
	LevelFail = "fail"
)

// Sections of the report of polix doctor, in the order it prints them.
const (
	SectionMachine    = "Machine"
	SectionRepository = "Repository"
	SectionAgents     = "Agents"
)

// sectionOf is, by known area of a finding, the section of the report that holds it. The area git is the exception
// that Section decides by level.
var sectionOf = map[string]string{
	"binary":       SectionMachine,
	"version":      SectionMachine,
	"path":         SectionMachine,
	"git":          SectionRepository,
	"repo":         SectionRepository,
	"workflow":     SectionRepository,
	"requirements": SectionRepository,
	"rules":        SectionRepository,
	"githooks":     SectionRepository,
	"state":        SectionRepository,
	"hooks":        SectionAgents,
	"memory":       SectionAgents,
	"plugin":       SectionAgents,
	"codex":        SectionAgents,
}

// Valid reports why f is not a finding: a known level, a known area and a message.
func (f Finding) Valid() error {
	_, known := sectionOf[f.Area]
	switch {
	case !slices.Contains([]string{LevelOK, LevelWarn, LevelFail}, f.Level):
		return fmt.Errorf("unknown level %q of a finding", f.Level)
	case f.Area == "" || f.Message == "":
		return errors.New("a finding needs an area and a message")
	case !known:
		return fmt.Errorf("unknown area %q of a finding", f.Area)
	}
	return nil
}

// Section returns the section of the report that holds the finding, from its area: git goes to Machine when it
// fails, since git is then missing from the PATH. It is empty for an unknown area.
func (f Finding) Section() string {
	if f.Area == "git" && f.Failure() {
		return SectionMachine
	}
	return sectionOf[f.Area]
}

// Valid reports why i is not an inspection: its setup must be valid, and a git that lists the hooks of its
// configuration was asked for them.
func (i Inspection) Valid() error {
	if i.ListsHooks && i.GitHooks == nil {
		return errors.New("an inspection where git lists hooks needs the hooks it listed")
	}
	return i.Setup.Valid()
}

// Text returns the message of the finding, followed by `: ` and its fix when it has one.
func (f Finding) Text() string {
	if f.Fix == "" {
		return f.Message
	}
	return f.Message + ": " + f.Fix
}

// Problem reports whether the finding is a warning or a failure.
func (f Finding) Problem() bool { return f.Level != LevelOK }

// Failure reports whether the finding is a failure.
func (f Finding) Failure() bool { return f.Level == LevelFail }
