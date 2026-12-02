package adapters

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// requirementsYAML is the key requirements: the names of the programs the repository requires on the PATH and of the
// environment variables it requires set, each in file order. The key is a list of programs, its short form, or a map
// with the keys programs and variables.
type requirementsYAML struct {
	programs  []string
	variables []string
}

// requirementsForm is the form of the key requirements, which the error of any other form shows.
const requirementsForm = "requirements takes a list of programs, as [go, golangci-lint], or a map with programs and " +
	"variables, as {programs: [go], variables: [GITHUB_TOKEN]}"

// UnmarshalYAML reads the key requirements: a list of program names, or a map whose keys programs and variables are
// lists of names. It checks the kind of each node before reading it, so another form (a single name, an item that is
// not a name, a key of the map that is not a list) is an error at the line of its node that shows the form, and an
// unknown key of the map is an error at its line, never an error of yaml. A null item is an empty name, which
// Workflow.Valid reports; an empty list is no requirement.
func (rs *requirementsYAML) UnmarshalYAML(n *yaml.Node) error {
	node := nodeYAML{n}.resolved()
	switch node.Kind {
	case yaml.SequenceNode:
		programs, err := requirementNames(node)
		if err != nil {
			return err
		}
		*rs = requirementsYAML{programs: programs}
		return nil
	case yaml.MappingNode:
		return rs.fromMap(node)
	case yaml.DocumentNode, yaml.ScalarNode, yaml.AliasNode:
	}
	return fmt.Errorf("line %d: %s", n.Line, requirementsForm)
}

// fromMap reads the map form of requirements, whose keys (workflow.RequirementsKeys) are each optional and written
// once: an unknown key or a repeated one is an error at its line.
func (rs *requirementsYAML) fromMap(n nodeYAML) error {
	var out requirementsYAML
	seen := map[string]int{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key := n.Content[i]
		if !slices.Contains(workflow.RequirementsKeys, key.Value) {
			return fmt.Errorf("line %d: requirements: unknown key %q: use %s", key.Line, key.Value,
				strings.Join(workflow.RequirementsKeys, " or "))
		}
		if first, ok := seen[key.Value]; ok {
			return fmt.Errorf("line %d: mapping key %q already defined at line %d", key.Line, key.Value, first)
		}
		seen[key.Value] = key.Line
		names, err := requirementList(nodeYAML{n.Content[i+1]}.resolved())
		if err != nil {
			return err
		}
		switch key.Value {
		case workflow.RequirementsPrograms:
			out.programs = names
		case workflow.RequirementsVariables:
			out.variables = names
		}
	}
	*rs = out
	return nil
}

// requirementList reads the value of a key of the map form: a list of names, or nothing when null.
func requirementList(n nodeYAML) ([]string, error) {
	if n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null" {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("line %d: %s", n.Line, requirementsForm)
	}
	return requirementNames(n)
}

// requirementNames reads the items of a list of names, each a scalar, at the line of the first that is not.
func requirementNames(n nodeYAML) ([]string, error) {
	var out []string
	for _, item := range n.Content {
		name, ok := nodeYAML{item}.resolved().text()
		if !ok {
			return nil, fmt.Errorf("line %d: %s", item.Line, requirementsForm)
		}
		out = append(out, name)
	}
	return out, nil
}
