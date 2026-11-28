package architecture

import (
	"fmt"
	"go/ast"
	"path"
	"strings"
	"testing"
)

// GOARCH-54: in the reference module every field of the wiring of a use case is required, so a literal of its In,
// its Store or its Port, or of kit.Kit, names every field of its type, and none as nil: a field added and never wired
// fails here, not at run time with a nil function.
func TestGOARCH54(t *testing.T) {
	checkRule(t, checkWiring,
		"examples/code/internal/app/demo/features/wire/wire_in_test.go:14: the literal of wire.Port leaves out the field Load",
		"examples/code/internal/app/demo/features/wire/wire_in_test.go:15: the literal of wire.Port sets the field Notify to nil",
		"examples/code/internal/app/demo/features/wire/wire_in_test.go:16: the literal of wire.In leaves out the field Kit",
		"examples/code/internal/app/demo/features/wire/wire_in_test.go:17: the literal of wire.Store leaves out the field Demos",
		"examples/code/internal/app/demo/features/wire/wire_in_test.go:17: the literal of wire.Store leaves out the field Others",
		"examples/code/internal/app/demo/features/wire/wire_in_test.go:18: the literal of kit.Kit leaves out the field Log",
		"examples/code/internal/app/demo/features/wire/wire_in_test.go:19: the literal of wire.Port sets the field Load to nil",
		"examples/code/internal/app/demo/features/wire/wire_ext_test.go:10: the literal of wire.Port leaves out the field Notify")
	checkAccepts(t, checkWiring, "wire_in_test.go:12:", "wire_in_test.go:13:", "wire_ext_test.go:11:")
}

func checkWiring(m *module) []string {
	wired := m.wiredStructs()
	var out []string
	for _, f := range m.files {
		imps := imports(f.ast)
		external := strings.HasSuffix(f.ast.Name.Name, "_test")
		ast.Inspect(f.ast, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			key := m.literalKey(f, lit.Type, imps, external)
			if fields, ok := wired[key]; ok {
				out = append(out, m.wiringGaps(f, lit, key, fields)...)
			}
			return true
		})
	}
	return out
}

// wiredStructs maps each struct of the wiring, by folder and name
// (examples/code/internal/app/book/features/lend.Port), to its
// fields in order: In, Store and Port of the in files of the use cases of the reference module, and kit.Kit.
func (m *module) wiredStructs() map[string][]string {
	out := map[string][]string{}
	for _, f := range m.files {
		var names []string
		switch {
		case f.dir == examplesPlatform+"kit" && f.kind != kindTest:
			names = []string{"Kit"}
		case strings.HasPrefix(f.dir+"/", examplesRoot) && f.kind == kindIn:
			names = []string{"In", "Store", "Port"}
		default:
			continue
		}
		for _, name := range names {
			ts := typeSpec(f.ast, name)
			if ts == nil {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			var fields []string
			for _, field := range st.Fields.List {
				for _, id := range field.Names {
					fields = append(fields, id.Name)
				}
				if len(field.Names) == 0 {
					fields = append(fields, embeddedName(field.Type))
				}
			}
			out[f.dir+"."+name] = fields
		}
	}
	return out
}

// literalKey returns the folder and name of the type of a literal of f
// (examples/code/internal/app/book/features/lend.Port), or ""
// when it is not a named type of the module: a bare name is of the package of f, unless f is an external test
// package, and a qualified one of the package its import names.
func (m *module) literalKey(f *goFile, expr ast.Expr, imps map[string]string, external bool) string {
	switch t := expr.(type) {
	case *ast.Ident:
		if external {
			return ""
		}
		return f.dir + "." + t.Name
	case *ast.SelectorExpr:
		x, ok := t.X.(*ast.Ident)
		if !ok {
			return ""
		}
		dir := m.moduleDir(imps[x.Name])
		if dir == "" {
			return ""
		}
		return dir + "." + t.Sel.Name
	}
	return ""
}

// wiringGaps reports each field of the struct key that the literal lit leaves out or sets to nil. A literal without
// keys lists every field, which Go demands, so only its nils count.
func (m *module) wiringGaps(f *goFile, lit *ast.CompositeLit, key string, fields []string) []string {
	i := strings.LastIndex(key, ".")
	typ := path.Base(key[:i]) + key[i:]
	given := map[string]bool{}
	var out []string
	for i, e := range lit.Elts {
		field, value := "", e
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			if k, ok := kv.Key.(*ast.Ident); ok {
				field = k.Name
			}
			value = kv.Value
		} else if i < len(fields) {
			field = fields[i]
		}
		given[field] = true
		if v, ok := value.(*ast.Ident); ok && v.Name == "nil" {
			out = append(out, fmt.Sprintf("%s: the literal of %s sets the field %s to nil: every field of the wiring "+
				"is required", m.pos(f, lit), typ, field))
		}
	}
	for _, field := range fields {
		if !given[field] {
			out = append(out, fmt.Sprintf("%s: the literal of %s leaves out the field %s: every field of the wiring "+
				"is required, so wire it", m.pos(f, lit), typ, field))
		}
	}
	return out
}

// embeddedName is the name of an embedded field: the name of its type, without pointer, package nor type arguments.
func embeddedName(t ast.Expr) string {
	for {
		switch e := t.(type) {
		case *ast.StarExpr:
			t = e.X
		case *ast.IndexExpr:
			t = e.X
		case *ast.IndexListExpr:
			t = e.X
		case *ast.SelectorExpr:
			return e.Sel.Name
		case *ast.Ident:
			return e.Name
		default:
			return ""
		}
	}
}
