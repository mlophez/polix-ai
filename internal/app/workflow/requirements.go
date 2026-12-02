package workflow

import (
	"regexp"
	"slices"
	"strings"
)

// requirements reports the problems of the program names of requirements: an empty name, a name with spaces around
// it or with a path separator, which the lookup would resolve against the working folder instead of the PATH, and a
// repeated name, each once.
func (v *validator) requirements(names []string) {
	seen := map[string]bool{}
	for _, p := range names {
		switch {
		case strings.TrimSpace(p) == "":
			v.add(0, "requirements: a program name cannot be empty")
		case strings.TrimSpace(p) != p:
			v.add(0, "requirements: %q has spaces around it: write the program name alone", p)
		case strings.ContainsAny(p, `/\`):
			v.add(0, "requirements: %q is a path: write the program name alone, as the PATH finds it", p)
		case seen[p]:
			v.add(0, "requirements: %q is repeated", p)
		}
		seen[p] = true
	}
}

// Git is the program polix itself runs to read every fact of the repository, which Programs adds to requirements.
const Git = "git"

// Programs returns the programs the PATH must run for the repository: those of requirements, in file order, followed
// by git (Git) when the list does not name it; nil without programs, also with only variables, where no program is
// looked up.
func (w Workflow) Programs() []string {
	if len(w.Requirements) == 0 {
		return nil
	}
	if slices.Contains(w.Requirements, Git) {
		return slices.Clone(w.Requirements)
	}
	return append(slices.Clone(w.Requirements), Git)
}

// variables reports the problems of the environment variable names of requirements: an empty name, a name that is
// not a POSIX name (a letter or _, then letters, digits or _), and a name repeated within the list, each once. The
// names are compared with their case, whatever the system.
func (v *validator) variables(names []string) {
	seen := map[string]bool{}
	for _, name := range names {
		switch {
		case name == "":
			v.add(0, "requirements: an environment variable name cannot be empty")
		case !variableName.MatchString(name):
			v.add(0, "requirements: %q is not a valid environment variable name", name)
		case seen[name]:
			v.add(0, "requirements: %q is repeated", name)
		}
		seen[name] = true
	}
}

// variableName is the form of a POSIX environment variable name.
var variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// RequirementsKeys are the keys of the map form of requirements, in the order of the reference.
var RequirementsKeys = []string{RequirementsPrograms, RequirementsVariables}

// RequirementsPrograms and RequirementsVariables are the keys of the map form of requirements.
const (
	RequirementsPrograms  = "programs"
	RequirementsVariables = "variables"
)
