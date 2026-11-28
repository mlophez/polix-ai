package architecture

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
	"testing"
)

// GOARCH-53: in the reference module the entry of a use case has injected only repositories, the Kit and its Port.
// In, in the in files, declares only the fields Store (its type Store), Kit (kit.Kit of
// examples/code/internal/platform/kit) and Port (its type Port). Store, in the in files, declares only fields of type
// store.Repository or store.Getter of examples/code/internal/platform/store, through the alias of a domain or not,
// and one Repository at most, of the aggregate of its own noun: it saves only one aggregate, of its domain, and reads
// the others through a Getter (MODEL-3).
func TestGOARCH53(t *testing.T) {
	checkRule(t, checkInjected,
		"examples/code/internal/app/demo/features/keep/keep_in.go:16: the field Counts of Store is a Repository of int: a "+
			"use case has the Repository of the aggregate of its noun demo at most, and a store.Getter of any other",
		"examples/code/internal/app/demo/features/keep/keep_in.go:17: the field Out of Store is io.Writer: a Store holds only "+
			"store.Repository and store.Getter fields",
		"examples/code/internal/app/demo/features/keep/keep_in.go:29: the field Out of In is io.Writer: In holds only its "+
			"Store, the Kit (kit.Kit) and its Port",
		"examples/code/internal/app/demo/features/keep/keep_in.go:30: In embeds io.Reader",
		"examples/code/internal/app/demo/features/keep/keep_in.go:18: Store embeds io.Closer",
		"examples/code/internal/app/demo/features/twice/twice_in.go:12: the field Copies of Store is a second "+
			"Repository: a command changes one aggregate, so its Store has one Repository at most")
	checkAccepts(t, checkInjected, "keep_in.go:14:", "keep_in.go:15:", "keep_in.go:26:", "keep_in.go:27:",
		"keep_in.go:28:")
}

func checkInjected(m *module) []string {
	info := m.typed()
	var out []string
	for _, f := range m.sources() {
		if f.kind != kindIn || !strings.HasPrefix(f.dir+"/", examplesRoot) {
			continue
		}
		for _, d := range f.ast.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, s := range typeSpecs(g) {
				st, ok := s.Type.(*ast.StructType)
				if !ok {
					continue
				}
				switch s.Name.Name {
				case "In":
					out = append(out, m.inFields(f, st, info)...)
				case "Store":
					out = append(out, m.storeFields(f, st, info)...)
				}
			}
		}
	}
	return out
}

// inFields reports each field of the struct In of the in file f that is not Store, Kit nor Port of their types.
func (m *module) inFields(f *goFile, st *ast.StructType, info *types.Info) []string {
	var out []string
	for _, field := range st.Fields.List {
		if len(field.Names) == 0 {
			out = append(out, fmt.Sprintf("%s: In embeds %s: In declares its Store, the Kit and its Port by name",
				m.pos(f, field), typeName(info.TypeOf(field.Type))))
			continue
		}
		key := m.namedKey(info.TypeOf(field.Type))
		for _, name := range field.Names {
			ok := (name.Name == "Store" && key == f.dir+".Store") || (name.Name == "Port" && key == f.dir+".Port") ||
				(name.Name == "Kit" && key == examplesPlatform+"kit.Kit")
			if !ok {
				out = append(out, fmt.Sprintf("%s: the field %s of In is %s: In holds only its Store, the Kit (kit.Kit) "+
					"and its Port", m.pos(f, field), name.Name, typeName(info.TypeOf(field.Type))))
			}
		}
	}
	return out
}

// storeFields reports each field of the struct Store of the in file f that is not a store.Repository of the aggregate
// of its noun nor a store.Getter, and each Repository after the first.
func (m *module) storeFields(f *goFile, st *ast.StructType, info *types.Info) []string {
	var out []string
	repositories := 0
	for _, field := range st.Fields.List {
		t := info.TypeOf(field.Type)
		if len(field.Names) == 0 {
			out = append(out, fmt.Sprintf("%s: Store embeds %s: a Store declares each repository by name",
				m.pos(f, field), typeName(t)))
			continue
		}
		kind, aggregate := m.storeContract(t)
		for _, name := range field.Names {
			own := kind == "Repository" && aggregate == examplesApp+f.place.noun
			if own {
				repositories++
			}
			switch {
			case own && repositories > 1:
				out = append(out, fmt.Sprintf("%s: the field %s of Store is a second Repository: a command changes one "+
					"aggregate, so its Store has one Repository at most (MODEL-3)", m.pos(f, field), name.Name))
			case kind == "":
				out = append(out, fmt.Sprintf("%s: the field %s of Store is %s: a Store holds only store.Repository "+
					"and store.Getter fields", m.pos(f, field), name.Name, typeName(t)))
			case kind == "Repository" && aggregate != examplesApp+f.place.noun:
				out = append(out, fmt.Sprintf("%s: the field %s of Store is a Repository of %s: a use case has the "+
					"Repository of the aggregate of its noun %s at most, and a store.Getter of any other", m.pos(f, field),
					name.Name, typeName(storeArg(t)), f.place.noun))
			}
		}
	}
	return out
}

// storeContract tells whether t, through aliases, is a Repository or a Getter of
// examples/code/internal/platform/store, and the folder of the package of the aggregate it stores; "" when it is
// neither.
func (m *module) storeContract(t types.Type) (string, string) {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || m.moduleDir(named.Obj().Pkg().Path()) != examplesPlatform+"store" {
		return "", ""
	}
	name := named.Obj().Name()
	if name != "Repository" && name != "Getter" {
		return "", ""
	}
	arg, ok := types.Unalias(storeArg(t)).(*types.Named)
	if !ok || arg.Obj().Pkg() == nil {
		return name, ""
	}
	return name, m.moduleDir(arg.Obj().Pkg().Path())
}

// storeArg returns the aggregate a store.Repository or store.Getter t stores, its second type argument, or nil.
func storeArg(t types.Type) types.Type {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.TypeArgs().Len() != 2 {
		return nil
	}
	return named.TypeArgs().At(1)
}

// typeName renders t as Go writes it in a file, with the name of each package: io.Writer, demo.Demo.
func typeName(t types.Type) string {
	if t == nil {
		return "an unknown type"
	}
	return types.TypeString(t, func(p *types.Package) string { return p.Name() })
}
