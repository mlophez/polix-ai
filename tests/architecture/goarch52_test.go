package architecture

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
	"testing"
)

// GOARCH-52: the adapters packages and the outputs of the reference module write a file through file.Write of
// internal/platform/file, a temporary file and a rename, never with os.WriteFile, which leaves half a file when the
// run stops meanwhile. The tests are left out.
func TestGOARCH52(t *testing.T) {
	checkRule(t, checkAtomicWrites,
		"examples/code/internal/app/demo/adapters/yaml/yaml.go:21: writes with os.WriteFile",
		"examples/code/internal/app/demo/features/build/build_out.go:6: writes with os.WriteFile")
	checkAccepts(t, checkAtomicWrites, "internal/app/cart/", "internal/app/order/", "internal/app/stock/")
}

func checkAtomicWrites(m *module) []string {
	info := m.typed()
	var out []string
	for _, f := range m.sources() {
		if !strings.HasPrefix(f.dir+"/", examplesRoot) || (f.place.level != levelAdapters && f.kind != kindOut) {
			continue
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if fn, ok := info.Uses[sel.Sel].(*types.Func); ok && fn.Pkg() != nil && fn.Pkg().Path() == "os" &&
				fn.Name() == "WriteFile" {
				out = append(out, fmt.Sprintf("%s: writes with os.WriteFile: write through file.Write of "+
					"internal/platform/file, which never leaves half a file", m.pos(f, sel)))
			}
			return true
		})
	}
	return out
}
