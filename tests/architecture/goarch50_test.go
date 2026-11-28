package architecture

import (
	"fmt"
	"strings"
	"testing"
)

// GOARCH-50: examples/code/ is the reference module, never part of the product: no file outside it, of
// internal/ or cmd/, imports a package of examples/code/.
func TestGOARCH50(t *testing.T) {
	checkRule(t, checkExamplesApart,
		"internal/app/cart/sample.go:4: imports the reference module examples/code/internal/app/demo: nothing outside "+
			"examples/code/ imports it")
	checkAccepts(t, checkExamplesApart, "examples/code/internal/app/demo/demo.go")
}

func checkExamplesApart(m *module) []string {
	var out []string
	for _, f := range m.files {
		if strings.HasPrefix(f.dir+"/", "examples/code/") {
			continue
		}
		for _, s := range f.ast.Imports {
			dir := m.moduleDir(strings.Trim(s.Path.Value, `"`))
			if dir == "examples/code" || strings.HasPrefix(dir, "examples/code/") {
				out = append(out, fmt.Sprintf("%s: imports the reference module %s: nothing outside "+
					"examples/code/ imports it", m.pos(f, s), dir))
			}
		}
	}
	return out
}
