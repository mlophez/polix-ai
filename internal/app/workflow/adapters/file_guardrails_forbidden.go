package adapters

import (
	"fmt"
	"strings"

	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// forbiddenYAML is an item of forbidden_commands or forbidden_skills, with the fields of workflow.GuardrailForbidden in its order, so it
// converts to one: Problems holds what is wrong with its values.
type forbiddenYAML struct {
	Pattern  string
	Reason   string
	Line     int
	Problems []string
}

// forbiddenItems reads the value n of the shortcut key, forbidden_commands or forbidden_skills, a list of maps like
// example: each item with the problems of its values (forbidden), or the error of maps that shows the form.
func (n nodeYAML) forbiddenItems(key, example string) ([]forbiddenYAML, error) {
	items, err := n.maps(key, example)
	var out []forbiddenYAML
	for _, item := range items {
		out = append(out, item.forbidden(key))
	}
	return out, err
}

// forbidden reads the item n of the shortcut key, forbidden_commands or forbidden_skills, a map at its line, with the
// problems of its values; the domain checks the rest of a pattern of forbidden_skills (Guardrails.Problems).
func (n placedYAML) forbidden(key string) forbiddenYAML {
	y := forbiddenYAML{Line: n.line}
	badPattern := false
	y.Problems = n.fields(key, workflow.ForbiddenKeys, func(k string, val nodeYAML) string {
		s, ok := val.text()
		if !ok {
			badPattern = badPattern || k == "pattern"
			return k + " must be a text"
		}
		if k == "pattern" {
			y.Pattern = s
		} else {
			y.Reason = s
		}
		return ""
	})
	if strings.TrimSpace(y.Pattern) == "" && !badPattern {
		y.Problems = append(y.Problems, fmt.Sprintf("guardrails.%s: an item needs a pattern", key))
	}
	return y
}
