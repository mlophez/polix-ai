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
// kept with its first item, and a map gives one item per glob of its path.
func (n nodeYAML) protected() ([]itemYAML, error) {
	const form = `path globs or maps of path and reason, as [".env", { path: ["secrets/**", "keys/**"], reason: "..." }]`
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
			out = append(out, placedYAML{item, n.itemLine(node)}.protectedItem()...)
		default:
			return nil, fmt.Errorf("line %d: guardrails.%s takes a list of %s", n.itemLine(node), key, form)
		}
	}
	return out, nil
}

// protectedItem reads the item n of protected_files written as a map at its line, with the problems of its values:
// one item per glob of its path, a text or a list of texts, each with the reason of the map. The problems go with
// the first item only, and a list keeps only its first blank glob, so each problem is reported once.
func (n placedYAML) protectedItem() []itemYAML {
	var globs []string
	badPath := false
	reason := ""
	problems := n.fields(workflow.ShortcutProtectedFiles, workflow.ProtectedKeys, func(k string, val nodeYAML) string {
		if k == "path" {
			var ok bool
			if globs, ok = val.globs(); !ok {
				badPath = true
				return "path must be a text or a list of texts"
			}
			return ""
		}
		s, ok := val.text()
		if !ok {
			return k + " must be a text"
		}
		reason = strings.TrimSpace(s)
		return ""
	})
	if len(globs) == 0 {
		if !badPath {
			problems = append(problems, fmt.Sprintf("guardrails.%s: an item needs a path",
				workflow.ShortcutProtectedFiles))
		}
		globs = []string{""}
	}
	out := make([]itemYAML, 0, len(globs))
	for i, g := range globs {
		y := itemYAML{Text: g, Line: n.line, Reason: reason}
		if i == 0 {
			y.Problems = problems
		}
		out = append(out, y)
	}
	return out
}

// globs reads n as the path of an item of protected_files: a text, or a list of texts, each alias among them as the
// text of its anchor; false for any other node. A blank text is no glob, and a list keeps only its first blank one.
func (n nodeYAML) globs() ([]string, bool) {
	if s, ok := n.text(); ok {
		if strings.TrimSpace(s) == "" {
			return nil, true
		}
		return []string{s}, true
	}
	if n.Kind != yaml.SequenceNode {
		return nil, false
	}
	out := make([]string, 0, len(n.Content))
	blank := false
	for _, c := range n.Content {
		s, ok := nodeYAML{c}.resolved().text()
		if !ok {
			return nil, false
		}
		if strings.TrimSpace(s) == "" {
			if blank {
				continue
			}
			blank = true
		}
		out = append(out, s)
	}
	return out, true
}
