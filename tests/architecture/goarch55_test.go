package architecture

import (
	"fmt"
	"go/ast"
	"go/token"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// GOARCH-55: the document of a use case of the reference module names, between backquotes in ## Data of other
// domains, every other module whose data it reads, and no module it does not read, so the map of who reads the
// storage of whom is the code and never drifts from it.
func TestGOARCH55(t *testing.T) {
	checkRule(t, checkDataOfOtherDomains,
		"examples/code/internal/app/demo/features/miss/miss.md: ## Data of other domains does not name `other`, whose data miss "+
			"reads: the table others in miss_out.go",
		"examples/code/internal/app/demo/features/undoc: has no undoc.md, so nothing names the modules whose data undoc reads: other",
		"examples/code/internal/app/demo/features/wire/wire.md: ## Data of other domains names `other`, whose data wire never reads")
	checkAccepts(t, checkDataOfOtherDomains, "features/read/", "features/quiet")
}

// otherDomainsSection is the heading of the section of a use case document that lists the modules it reads.
const otherDomainsSection = "Data of other domains"

// createTable finds the tables a DDL creates.
var createTable = regexp.MustCompile(`(?i)CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?(\w+)`)

func checkDataOfOtherDomains(m *module) []string {
	docs := map[string]*mdFile{}
	for _, d := range m.docs {
		docs[d.dir+"/"+d.name] = d
	}
	tables := m.exampleTables()
	nouns := map[string]bool{}
	for _, dir := range m.dirs {
		if at := placeOf(dir); at.level == levelDomain && strings.HasPrefix(dir+"/", examplesRoot) {
			nouns[at.noun] = true
		}
	}
	var out []string
	for _, uc := range m.useCases() {
		if !strings.HasPrefix(uc.dir+"/", examplesRoot) {
			continue
		}
		reads := m.otherDomainsRead(uc, tables)
		d := docs[uc.dir+"/"+uc.verb+".md"]
		if d == nil {
			if len(reads) > 0 {
				out = append(out, fmt.Sprintf("%s: has no %s.md, so nothing names the modules whose data %s reads: %s",
					uc.dir, uc.verb, uc.verb, strings.Join(slices.Sorted(maps.Keys(reads)), ", ")))
			}
			continue
		}
		text := markdownSections(d.text)[otherDomainsSection]
		for _, noun := range slices.Sorted(maps.Keys(reads)) {
			if !strings.Contains(text, "`"+noun+"`") {
				out = append(out, fmt.Sprintf("%s: ## %s does not name `%s`, whose data %s reads: %s", d.rel,
					otherDomainsSection, noun, uc.verb, reads[noun]))
			}
		}
		for _, noun := range slices.Sorted(maps.Keys(nouns)) {
			if _, read := reads[noun]; !read && noun != uc.noun && strings.Contains(text, "`"+noun+"`") {
				out = append(out, fmt.Sprintf("%s: ## %s names `%s`, whose data %s never reads", d.rel,
					otherDomainsSection, noun, uc.verb))
			}
		}
	}
	return out
}

// sqlTable is a table that the DDL of an adapters package of the reference module creates: its noun, and the pattern
// of an SQL statement that reads or writes it (after FROM, JOIN, INTO or UPDATE), so a message that only names it
// is not a read.
type sqlTable struct {
	noun string
	read *regexp.Regexp
}

// exampleTables maps each table that the DDL of an adapters package of the reference module creates to its noun.
func (m *module) exampleTables() map[string]sqlTable {
	out := map[string]sqlTable{}
	for _, f := range m.sources() {
		if f.place.level != levelAdapters || !strings.HasPrefix(f.dir+"/", examplesRoot) {
			continue
		}
		for _, s := range stringLiterals(f.ast) {
			for _, match := range createTable.FindAllStringSubmatch(s, -1) {
				out[match[1]] = sqlTable{noun: f.place.noun,
					read: regexp.MustCompile(`(?i)\b(?:FROM|JOIN|INTO|UPDATE)\s+` + regexp.QuoteMeta(match[1]) + `\b`)}
			}
		}
	}
	return out
}

// otherDomainsRead maps each module other than its own whose data the use case uc reads to the first evidence of
// it: a type of the module in the fields of its Store, an import of an adapters package of the module in an out
// file, or a table the module creates named in a string of an out file.
func (m *module) otherDomainsRead(uc *useCase, tables map[string]sqlTable) map[string]string {
	out := map[string]string{}
	add := func(noun, why string) {
		if _, ok := out[noun]; !ok && noun != uc.noun {
			out[noun] = why
		}
	}
	for _, f := range uc.all[kindIn] {
		spec := typeSpec(f.ast, "Store")
		if spec == nil {
			continue
		}
		imps := imports(f.ast)
		ast.Inspect(spec.Type, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if x, ok := sel.X.(*ast.Ident); ok {
					if dir := m.moduleDir(imps[x.Name]); placeOf(dir).level == levelDomain {
						add(placeOf(dir).noun, fmt.Sprintf("%s.%s in the Store of %s", x.Name, sel.Sel.Name, f.name))
					}
				}
			}
			return true
		})
	}
	for _, f := range uc.all[kindOut] {
		for _, p := range slices.Sorted(maps.Values(imports(f.ast))) {
			if dir := m.moduleDir(p); placeOf(dir).level == levelAdapters {
				add(placeOf(dir).noun, fmt.Sprintf("imports %s in %s", dir, f.name))
			}
		}
		for _, s := range stringLiterals(f.ast) {
			for _, table := range slices.Sorted(maps.Keys(tables)) {
				if tables[table].read.MatchString(s) {
					add(tables[table].noun, fmt.Sprintf("the table %s in %s", table, f.name))
				}
			}
		}
	}
	return out
}

// stringLiterals returns the values of the string literals of f, its imports left out.
func stringLiterals(f *ast.File) []string {
	var out []string
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			continue
		}
		ast.Inspect(d, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if s, err := strconv.Unquote(lit.Value); err == nil {
					out = append(out, s)
				}
			}
			return true
		})
	}
	return out
}
