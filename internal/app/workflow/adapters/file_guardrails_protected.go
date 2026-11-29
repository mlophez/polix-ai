package adapters

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// protected reads the value n of protected_files, a list whose items are each a path glob or a map of path and
// reason, each alias, of the list or of an item, as the value of its anchor and each item at the line of itemLine:
// null is an empty list, and any other node is an error that shows the form. The problems of the values of a map are
// kept with its item.
func (n nodeYAML) protected() ([]itemYAML, error) {
	const form = `path globs or maps of path and reason, as [".env", { path: "secrets/**", reason: "..." }]`
	key := workflow.ShortcutProtectedFiles
	list := n.resolved()
	if list.ShortTag() == "!!null" {
		return nil, nil
	}
	if list.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("line %d: guardrails.%s takes a list of %s", n.Line, key, form)
	}
	out := make([]itemYAML, 0, len(list.Content))
	for _, node := range list.Content {
		item := nodeYAML{node}.resolved()
		switch item.Kind {
		case yaml.ScalarNode:
			out = append(out, itemYAML{Text: item.Value, Line: n.itemLine(node)})
		case yaml.MappingNode:
			out = append(out, placedYAML{item, n.itemLine(node)}.protectedItem())
		default:
			return nil, fmt.Errorf("line %d: guardrails.%s takes a list of %s", n.itemLine(node), key, form)
		}
	}
	return out, nil
}

// protectedItem reads the item n of protected_files written as a map at its line, with the problems of its values.
func (n placedYAML) protectedItem() itemYAML {
	y := itemYAML{Line: n.line}
	badPath := false
	y.Problems = n.fields(workflow.ShortcutProtectedFiles, workflow.ProtectedKeys, func(k string, val nodeYAML) string {
		s, ok := val.text()
		if !ok {
			badPath = badPath || k == "path"
			return k + " must be a text"
		}
		if k == "path" {
			y.Text = s
		} else {
			y.Reason = strings.TrimSpace(s)
		}
		return ""
	})
	if strings.TrimSpace(y.Text) == "" && !badPath {
		y.Problems = append(y.Problems, fmt.Sprintf("guardrails.%s: an item needs a path",
			workflow.ShortcutProtectedFiles))
	}
	return y
}
