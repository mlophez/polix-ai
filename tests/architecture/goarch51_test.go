package architecture

import (
	"fmt"
	"go/ast"
	"go/types"
	"path"
	"strings"
	"testing"
)

// GOARCH-51: an aggregate of the reference module, an exported struct T of a domain of examples/code/ whose
// package declares RehydrateT, is always valid because only its constructors build it: outside its package no
// literal with fields builds a T (the empty T{}, the zero value returned with an error, is admitted), RehydrateT is
// called only by the adapters packages of its noun, and NewT only by the logic files of a use case. The tests are
// left out.
func TestGOARCH51(t *testing.T) {
	checkRule(t, checkAggregateBuilders,
		"examples/code/internal/app/demo/features/build/build_in.go:9: calls demo.NewDemo outside the logic of a use case",
		"examples/code/internal/app/demo/features/build/build_in.go:13: calls demo.RehydrateDemo outside the adapters of demo",
		"examples/code/internal/app/demo/features/build/build_in.go:14: builds demo.Demo with a literal outside its package")
	checkAccepts(t, checkAggregateBuilders, "build_logic.go", "examples/code/internal/app/demo/adapters/yaml/",
		"examples/code/internal/app/demo/demo.go")
}

func checkAggregateBuilders(m *module) []string {
	aggregates := m.aggregates()
	info := m.typed()
	var out []string
	for _, f := range m.sources() {
		if !strings.HasPrefix(f.dir+"/", examplesRoot) {
			continue
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				key := m.namedKey(info.TypeOf(n))
				if dir, _, _ := strings.Cut(key, "."); aggregates[key] && dir != f.dir && len(n.Elts) > 0 {
					out = append(out, fmt.Sprintf("%s: builds %s with a literal outside its package: it is built only "+
						"by its New and Rehydrate, which check its invariants", m.pos(f, n), shortType(key)))
				}
			case *ast.CallExpr:
				if v := m.aggregateCall(f, n, aggregates, info); v != "" {
					out = append(out, v)
				}
			}
			return true
		})
	}
	return out
}

// aggregateCall tells why the call n of the file f to a constructor of an aggregate is out of place, or "":
// Rehydrate<T> belongs to the adapters of its noun and New<T> to the logic of a use case.
func (m *module) aggregateCall(f *goFile, n *ast.CallExpr, aggregates map[string]bool, info *types.Info) string {
	var id *ast.Ident
	switch fun := n.Fun.(type) {
	case *ast.Ident:
		id = fun
	case *ast.SelectorExpr:
		id = fun.Sel
	default:
		return ""
	}
	fn, ok := info.Uses[id].(*types.Func)
	if !ok || fn.Pkg() == nil {
		return ""
	}
	dir := m.moduleDir(fn.Pkg().Path())
	if dir == f.dir {
		return ""
	}
	name := path.Base(dir) + "." + fn.Name()
	if t, ok := strings.CutPrefix(fn.Name(), "Rehydrate"); ok && aggregates[dir+"."+t] {
		if f.place.level != levelAdapters || f.place.noun != path.Base(dir) {
			return fmt.Sprintf("%s: calls %s outside the adapters of %s: only they rebuild what was stored",
				m.pos(f, n), name, path.Base(dir))
		}
	}
	if t, ok := strings.CutPrefix(fn.Name(), "New"); ok && aggregates[dir+"."+t] && f.kind != kindLogic {
		return fmt.Sprintf("%s: calls %s outside the logic of a use case: only the logic creates an aggregate",
			m.pos(f, n), name)
	}
	return ""
}

// aggregates returns the aggregates of the reference module, as folder.Name: the exported structs of its domains
// whose package declares the function Rehydrate<Name>.
func (m *module) aggregates() map[string]bool {
	rehydrated := map[string]bool{}
	for _, f := range m.sources() {
		if f.kind != kindDomain || !strings.HasPrefix(f.dir+"/", examplesRoot) {
			continue
		}
		for _, d := range f.ast.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil {
				if t, ok := strings.CutPrefix(fn.Name.Name, "Rehydrate"); ok {
					rehydrated[f.dir+"."+t] = true
				}
			}
		}
	}
	out := map[string]bool{}
	for key := range m.domainStructs() {
		if rehydrated[key] {
			out[key] = true
		}
	}
	return out
}

// namedKey returns the named type t is, through pointers and aliases, as folder.Name, or "".
func (m *module) namedKey(t types.Type) string {
	if t == nil {
		return ""
	}
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return ""
	}
	return m.moduleDir(named.Obj().Pkg().Path()) + "." + named.Obj().Name()
}
