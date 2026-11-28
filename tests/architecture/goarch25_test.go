package architecture

import (
	"fmt"
	"go/ast"
	"go/token"
	"testing"
)

// GOARCH-25: an exported struct of internal/app/ has only exported fields: the structs that go from one part to
// another (domain, Request, Response, Output, Adapter) are open to read. Unexported structs, details of one file,
// are free, and so are the structs of an adapters package, which keep their cache and its mutex unexported, and the
// opaque value objects of the reference module, whose one unexported value only their New<Type> builds.
func TestGOARCH25(t *testing.T) {
	checkRule(t, checkExportedFields, "internal/app/order/line.go:6: Line has the unexported field price",
		"examples/code/internal/app/demo/demo.go:17: Pair has the unexported field a")
	checkAccepts(t, checkExportedFields, "internal/app/order/adapters/", "internal/app/stock/adapters/",
		"Code has the unexported field")
}

func checkExportedFields(m *module) []string {
	values := m.opaqueValues()
	var out []string
	for _, f := range m.sources() {
		if f.place.level == levelAdapters {
			continue
		}
		for _, d := range f.ast.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.TYPE {
				continue
			}
			for _, t := range typeSpecs(g) {
				st, ok := t.Type.(*ast.StructType)
				if !ok || !t.Name.IsExported() || values[f.dir+"."+t.Name.Name] {
					continue
				}
				for _, field := range st.Fields.List {
					for _, id := range fieldNames(field) {
						if !id.IsExported() {
							out = append(out, fmt.Sprintf("%s: %s has the unexported field %s", m.pos(f, id), t.Name.Name,
								id.Name))
						}
					}
				}
			}
		}
	}
	return out
}

// fieldNames returns the names of a field of a struct; an embedded field is named after its type.
func fieldNames(field *ast.Field) []*ast.Ident {
	if len(field.Names) > 0 {
		return field.Names
	}
	t := field.Type
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}
	switch t := t.(type) {
	case *ast.Ident:
		return []*ast.Ident{t}
	case *ast.SelectorExpr:
		return []*ast.Ident{t.Sel}
	}
	return nil
}
