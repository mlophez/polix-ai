// Package architecture checks the architecture rules GOARCH-* of ai/rules/architecture.yaml on the Go AST of a
// module: its internal/ and cmd/ folders. It only parses the files, so the module does not need to compile.
package architecture

import (
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"gopkg.in/yaml.v3"
)

// level is the kind of code of a folder, from its depth (GOARCH-1).
type level int

// kind is what a file is, from the level of its folder and its name (GOARCH-1).
type kind int

// place is where a folder sits in the layout: its level and the names along its path.
type place struct {
	level                   level
	noun, verb, helper, lib string // the folders of the path that name the domain, use case, helper and library
	why                     string // why a folder is out of the layout
}

// goFile is one parsed Go file of the module.
type goFile struct {
	rel   string // path relative to the root, with slashes
	dir   string // folder relative to the root, with slashes (internal/app/rule/features/check)
	pkg   string // name of the folder of the package (check)
	name  string // base name (check_in.go)
	place place  // place of its folder
	kind  kind
	ast   *ast.File
}

// mdFile is one Markdown file of internal/.
type mdFile struct {
	rel, dir, name, text string
	place                place
}

// module is the parsed module under check.
type module struct {
	path   string // module path of go.mod, or "" without one
	fset   *token.FileSet
	files  []*goFile
	docs   []*mdFile
	dirs   []string // folders of internal/ and cmd/, testdata/ left out, relative to the root, with slashes
	broken []string // files that do not parse, with their error

	typesOnce sync.Once
	info      *types.Info // types of the sources of internal/, filled by typed
}

// sourceImporter type-checks the packages of internal/ of the module from their sources, on demand, and takes the
// standard library from the compiler. Any other import, and a package of an import cycle (GOARCH-7), is an empty
// package: its names do not resolve, which the checker reports and typed ignores.
type sourceImporter struct {
	m    *module
	std  types.Importer
	pkgs map[string][]*goFile // sources by folder
	done map[string]*types.Package
	busy map[string]bool
}

// useCase holds the files of one use case folder, internal/app/<noun>/features/<verb>/, by kind.
type useCase struct {
	dir, noun, verb string
	files           map[kind]*goFile   // the main file of each kind: <verb>_in.go, <verb>_logic.go, <verb>_out.go
	all             map[kind][]*goFile // every file of each kind: its main file first, then its siblings by name
}

// ref is a use of a top-level name declared in another file of the same package.
type ref struct {
	name string
	node ast.Node
	decl *goFile
}

// badRoot is a module that breaks every rule with a deterministic check, to prove that each check detects it.
const badRoot = "testdata/bad"

const (
	levelOutside   level = iota // out of the layout
	levelInternal               // internal/: only app/ and platform/
	levelApp                    // internal/app/ and examples/code/internal/app/: only domain folders
	levelPlatform               // internal/platform/: only library folders
	levelDomain                 // internal/app/<noun>/
	levelFeatures               // internal/app/<noun>/features/: only use case folders
	levelAdapters               // internal/app/<noun>/adapters/: the shared code that reads files of its noun
	levelUseCase                // internal/app/<noun>/features/<verb>/
	levelHelper                 // internal/app/<noun>/features/<verb>/<helper>/
	levelLibrary                // internal/platform/<lib>/
	levelCmd                    // cmd/ and its folders
	levelReference              // examples/code/: the reference module, laid out as the root, internal/ and cmd/
)

const (
	kindUnknown  kind = iota // a file its folder does not admit
	kindDomain               // any Go file of a domain: <noun>.go, the entity, or a <topic>.go
	kindIn                   // <verb>_in.go of a use case, or a sibling <verb>_in_<topic>.go
	kindLogic                // <verb>_logic.go of a use case, or a sibling <verb>_logic_<topic>.go
	kindOut                  // <verb>_out.go of a use case, or a sibling <verb>_out_<topic>.go
	kindHelper               // <helper>.go or <helper>_*.go of a helper
	kindAdapters             // any Go file of an adapters package, whose name checkLayout judges against its structs
	kindLibrary              // any Go file of a library
	kindCmd                  // any Go file of cmd/
	kindTest                 // any *_test.go
)

// root is the module under check; by default the root of the repository, two folders up.
var root = flag.String("root", "../..", "root of the module whose architecture is checked")

// loaded caches the parsed modules by root, shared by the tests of every rule.
var loaded sync.Map

// useCaseFiles are the kinds of the main files of a use case, from input to output (GOARCH-1, GOARCH-3): the
// main file of kind k of the use case verb is <verb>_<k>.go (check_in.go), and each may have siblings of its kind,
// <verb>_<k>_<topic>.go (answer_in_claude.go).
var useCaseFiles = []struct {
	kind string
	of   kind
}{{"in", kindIn}, {"logic", kindLogic}, {"out", kindOut}}

// versionSuffix is the major version at the end of an import path, which is not the name of the package.
var versionSuffix = regexp.MustCompile(`[./]v[0-9]+$`)

// TestParses reports the files of the module under check that do not parse, once, instead of failing every rule.
func TestParses(t *testing.T) {
	for _, b := range mustLoad(t, *root).broken {
		t.Error(b)
	}
}

// checkRule runs check on the module under check, where it must find nothing, and on testdata/bad, where every
// string of want must appear in some violation it finds.
func checkRule(t *testing.T, check func(*module) []string, want ...string) {
	t.Helper()
	rule := strings.TrimPrefix(t.Name(), "Test")
	t.Run("module", func(t *testing.T) {
		got := inScope(t, rule, check(mustLoad(t, *root)))
		sort.Strings(got)
		for _, v := range got {
			t.Error(v)
		}
	})
	t.Run("detects", func(t *testing.T) {
		got := strings.Join(check(mustLoad(t, badRoot)), "\n")
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("no violation mentions %q; found:\n%s", w, got)
			}
		}
	})
}

// The reference module, which some rules leave out of their scope, laid out as the root: examplesApp holds its domains
// and examplesPlatform its libraries.
const (
	examplesRoot     = "examples/code/"
	examplesApp      = examplesRoot + "internal/app/"
	examplesPlatform = examplesRoot + "internal/platform/"
)

// inScope drops the violations of the reference module when the rule (GOARCH13 for GOARCH-13) leaves it out of its
// scope in ai/rules/architecture.yaml: the module follows the target architecture, and the scope of each rule says
// whether it applies to it. A rule that has no entry there keeps every violation.
func inScope(t *testing.T, rule string, got []string) []string {
	t.Helper()
	scopes := ruleScopes(t)
	scope, ok := scopes[rule]
	if !ok || coversExamples(scope) {
		return got
	}
	var out []string
	for _, v := range got {
		if !strings.HasPrefix(v, examplesRoot) {
			out = append(out, v)
		}
	}
	return out
}

// coversExamples reports whether a scope reaches the files of the reference module.
func coversExamples(scope []string) bool {
	for _, g := range scope {
		if strings.HasPrefix(g, examplesRoot) || strings.HasPrefix(g, "examples/**") {
			return true
		}
	}
	return false
}

// scopesOnce caches the scopes of the rules of ai/rules/architecture.yaml, by id without separators.
var (
	scopesOnce sync.Once
	scopes     map[string][]string
	errScopes  error
)

// ruleScopes reads the scope of each rule of ai/rules/architecture.yaml of the module under check, by id without
// separators (GOARCH13); none without the file.
func ruleScopes(t *testing.T) map[string][]string {
	t.Helper()
	scopesOnce.Do(func() {
		scopes = map[string][]string{}
		data, err := os.ReadFile(filepath.Join(*root, "ai", "rules", "architecture.yaml"))
		if errors.Is(err, fs.ErrNotExist) {
			return
		}
		if err != nil {
			errScopes = err
			return
		}
		var doc struct {
			Rules []struct {
				ID    string   `yaml:"id"`
				Scope []string `yaml:"scope"`
			} `yaml:"rules"`
		}
		if errScopes = yaml.Unmarshal(data, &doc); errScopes != nil {
			return
		}
		for _, r := range doc.Rules {
			scopes[strings.ReplaceAll(r.ID, "-", "")] = r.Scope
		}
	})
	if errScopes != nil {
		t.Fatal(errScopes)
	}
	return scopes
}

// checkAccepts runs check on testdata/bad, where no violation may mention a string of good: the good cases that
// the rule admits.
func checkAccepts(t *testing.T, check func(*module) []string, good ...string) {
	t.Helper()
	t.Run("accepts", func(t *testing.T) {
		for _, v := range check(mustLoad(t, badRoot)) {
			for _, g := range good {
				if strings.Contains(v, g) {
					t.Errorf("a good case is reported: %s", v)
				}
			}
		}
	})
}

// typeSpecs returns the types that the declaration g declares; none when it is not a type declaration.
func typeSpecs(g *ast.GenDecl) []*ast.TypeSpec {
	var out []*ast.TypeSpec
	for _, s := range g.Specs {
		if t, ok := s.(*ast.TypeSpec); ok {
			out = append(out, t)
		}
	}
	return out
}

// valueSpecs returns the constants or variables that the declaration g declares; none when it declares neither.
func valueSpecs(g *ast.GenDecl) []*ast.ValueSpec {
	var out []*ast.ValueSpec
	for _, s := range g.Specs {
		if v, ok := s.(*ast.ValueSpec); ok {
			out = append(out, v)
		}
	}
	return out
}

// mustLoad parses the module at root once per run.
func mustLoad(t *testing.T, root string) *module {
	t.Helper()
	if v, ok := loaded.Load(root); ok {
		if m, ok := v.(*module); ok {
			return m
		}
	}
	m, err := load(root)
	if err != nil {
		t.Fatal(err)
	}
	if root == badRoot && len(m.broken) > 0 {
		t.Fatal(strings.Join(m.broken, "\n"))
	}
	loaded.Store(root, m)
	return m
}

// load parses every Go file of internal/, examples/code/ and cmd/ under root, and the Markdown files of internal/ and
// examples/code/, and lists their folders. Folders named testdata are left out. A file that does not parse is listed in broken and left out.
func load(root string) (*module, error) {
	m := &module{fset: token.NewFileSet(), path: modulePath(root)}
	for _, top := range []string{"internal", "cmd", "examples/code"} {
		base := filepath.Join(root, top)
		if _, err := os.Stat(base); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		err := filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if d.Name() == "testdata" {
					return filepath.SkipDir
				}
				m.dirs = append(m.dirs, rel)
				return nil
			}
			dir := path.Dir(rel)
			at := placeOf(dir)
			switch filepath.Ext(p) {
			case ".go":
				f, err := parser.ParseFile(m.fset, p, nil, parser.ParseComments)
				if err != nil {
					m.broken = append(m.broken, fmt.Sprintf("%s: does not parse: %v", rel, err))
					return nil
				}
				g := &goFile{rel: rel, dir: dir, pkg: path.Base(dir), name: d.Name(), place: at, ast: f}
				g.kind = classify(at, g.name)
				m.files = append(m.files, g)
			case ".md":
				if top != "cmd" {
					data, err := os.ReadFile(p)
					if err != nil {
						return err
					}
					m.docs = append(m.docs, &mdFile{rel: rel, dir: dir, name: d.Name(), text: string(data), place: at})
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return m, nil
}

// modulePath reads the module path of the go.mod at root, or "" without one.
func modulePath(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}
	for l := range strings.SplitSeq(string(data), "\n") {
		if p, ok := strings.CutPrefix(strings.TrimSpace(l), "module "); ok {
			return strings.TrimSpace(p)
		}
	}
	return ""
}

// placeOf tells where the folder dir, relative to the root, sits in the layout, from its depth (GOARCH-1). The
// reference module examples/code/ is laid out as the root: its internal/ and cmd/ sit as those of the root do.
func placeOf(dir string) place {
	parts := strings.Split(dir, "/")
	base := 0 // the index of the top folder of the layout: 2 in the reference module
	if len(parts) > 1 && parts[0] == "examples" && parts[1] == "code" {
		if len(parts) == 2 {
			return place{level: levelReference}
		}
		base = 2
	}
	switch {
	case parts[base] == "cmd":
		return place{level: levelCmd}
	case parts[base] != "internal":
		return place{why: "out of internal/ and cmd/, of the root or of examples/code/"}
	case len(parts) == base+1:
		return place{level: levelInternal}
	}
	switch parts[base+1] {
	case "app":
		return placeOfApp(parts, base)
	case "platform":
		switch len(parts) - base {
		case 2:
			return place{level: levelPlatform}
		case 3:
			return place{level: levelLibrary, lib: parts[base+2]}
		}
		return place{why: fmt.Sprintf("a folder below the library %s, which holds no folder but testdata/",
			strings.Join(parts[:base+3], "/"))}
	}
	return place{why: "internal/ holds only app/ and platform/"}
}

// opaqueValues returns the opaque value objects of the reference module, by folder and name: the exported structs
// of its domains whose only field is one unexported value, which only their New<Type> builds, so the compiler keeps
// any other code from building an invalid one (GOARCH-25, GOARCH-27).
func (m *module) opaqueValues() map[string]bool {
	out := map[string]bool{}
	for _, f := range m.sources() {
		if f.place.level != levelDomain || !strings.HasPrefix(f.dir+"/", examplesRoot) {
			continue
		}
		for _, d := range f.ast.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.TYPE {
				continue
			}
			for _, t := range typeSpecs(g) {
				if st, ok := t.Type.(*ast.StructType); ok && t.Name.IsExported() && opaque(st) {
					out[f.dir+"."+t.Name.Name] = true
				}
			}
		}
	}
	return out
}

// opaque reports whether the struct st has one field, of one unexported name.
func opaque(st *ast.StructType) bool {
	return len(st.Fields.List) == 1 && len(st.Fields.List[0].Names) == 1 && !st.Fields.List[0].Names[0].IsExported()
}

// placeOfApp tells where the folder of internal/app/, or of examples/code/internal/app/, whose path is parts and
// whose top folder is parts[base], sits in the layout: a domain internal/app/<noun>/, its folders features/ and
// adapters/, a use case internal/app/<noun>/features/<verb>/ and its helper below it. In the reference module the
// adapters are one package per technology, examples/code/internal/app/<noun>/adapters/<technology>/, each an
// adapters package; adapters/ itself holds only those folders. Any other folder of a domain is out of the layout.
func placeOfApp(parts []string, base int) place {
	rel := parts[base:]
	switch len(rel) {
	case 2:
		return place{level: levelApp}
	case 3:
		return place{level: levelDomain, noun: rel[2]}
	}
	noun := rel[2]
	switch rel[3] {
	case "adapters":
		if len(rel) == 4 || (len(rel) == 5 && base > 0) {
			return place{level: levelAdapters, noun: noun}
		}
		return place{why: fmt.Sprintf("a folder below the adapters package %s, which holds no folder but testdata/",
			strings.Join(parts[:base+4], "/"))}
	case "features":
	default:
		return place{why: fmt.Sprintf("a domain folder holds only its domain files, their tests, features/ and "+
			"adapters/: use case folders go in features/, as %s/%s/features/%s", strings.Join(parts[:base+2], "/"),
			noun, rel[3])}
	}
	switch len(rel) {
	case 4:
		return place{level: levelFeatures, noun: noun}
	case 5:
		return place{level: levelUseCase, noun: noun, verb: rel[4]}
	case 6:
		return place{level: levelHelper, noun: noun, verb: rel[4], helper: rel[5]}
	}
	return place{why: fmt.Sprintf("a folder below the helper %s, which holds no folder but testdata/",
		strings.Join(parts[:base+6], "/"))}
}

// classify tells what the file name of a folder at is (GOARCH-1): a test at any level but features/; any Go file
// of a domain, the entity <noun>.go or a <topic>.go, but a <noun>_<topic>.go; <verb>_in.go, <verb>_logic.go or <verb>_out.go of a use case,
// or one of their siblings <verb>_in_<topic>.go, <verb>_logic_<topic>.go and <verb>_out_<topic>.go, of the kind of
// its main file; a helper file <helper>.go or <helper>_*.go; any file of an adapters package, whose name
// checkLayout judges against the structs of the package; any file of a library or of cmd/. Anything else is
// unknown.
func classify(at place, name string) kind {
	if strings.HasSuffix(name, "_test.go") && at.level != levelFeatures {
		return kindTest
	}
	stem := strings.TrimSuffix(name, ".go")
	switch at.level {
	case levelDomain:
		if !strings.HasPrefix(stem, at.noun+"_") {
			return kindDomain
		}
	case levelUseCase:
		for _, f := range useCaseFiles {
			if main := mainFile(at.verb, f.kind); name == main || siblingOf(stem, main) {
				return f.of
			}
		}
	case levelHelper:
		if stem == at.helper || strings.HasPrefix(stem, at.helper+"_") {
			return kindHelper
		}
	case levelAdapters:
		return kindAdapters
	case levelLibrary:
		return kindLibrary
	case levelCmd:
		return kindCmd
	default:
	}
	return kindUnknown
}

// mainFile is the name of the main file of kind k (in, logic or out) of the use case verb: <verb>_<k>.go.
func mainFile(verb, k string) string {
	return verb + "_" + k + ".go"
}

// siblingOf reports whether stem, a file name without .go, is a sibling <main>_<topic> of the main file of a use
// case main (check_in.go), with a topic that is not empty.
func siblingOf(stem, main string) bool {
	topic, ok := strings.CutPrefix(stem, strings.TrimSuffix(main, ".go")+"_")
	return ok && topic != ""
}

// sibling reports whether f is a sibling of a main file of its use case: <verb>_in_<topic>.go,
// <verb>_logic_<topic>.go or <verb>_out_<topic>.go.
func (f *goFile) sibling() bool {
	switch f.kind {
	case kindIn, kindLogic, kindOut:
		for _, u := range useCaseFiles {
			if f.name == mainFile(f.place.verb, u.kind) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// file is the name of the main file of kind k (in, logic or out) of the use case: <verb>_<k>.go (check_in.go).
func (uc *useCase) file(k string) string {
	return mainFile(uc.verb, k)
}

// name is the name of the use case, <Verb><Noun> (CheckRule), the title of its document.
func (uc *useCase) name() string {
	return camel(uc.verb) + camel(uc.noun)
}

// pos renders the position of n in f as path:line.
func (m *module) pos(f *goFile, n ast.Node) string {
	return fmt.Sprintf("%s:%d", f.rel, m.fset.Position(n.Pos()).Line)
}

// sources returns the files of internal/app/ and of examples/code/internal/app/ that are not tests: domains, use cases, helpers
// and adapters packages.
func (m *module) sources() []*goFile {
	var out []*goFile
	for _, f := range m.files {
		if appRoot(f.dir) && f.kind != kindTest {
			out = append(out, f)
		}
	}
	return out
}

// appRoot reports whether the folder dir is below internal/app/ or examples/code/internal/app/, that of the reference
// module.
func appRoot(dir string) bool {
	return strings.HasPrefix(dir+"/", "internal/app/") || strings.HasPrefix(dir+"/", examplesApp)
}

// packages groups the sources of internal/app/ and examples/code/internal/app/ by folder.
func (m *module) packages() map[string][]*goFile {
	out := map[string][]*goFile{}
	for _, f := range m.sources() {
		out[f.dir] = append(out[f.dir], f)
	}
	return out
}

// compiled groups the files of internal/ that are not tests by folder, for the type checker.
func (m *module) compiled() map[string][]*goFile {
	out := map[string][]*goFile{}
	for _, f := range m.files {
		if f.place.level != levelCmd && f.kind != kindTest {
			out[f.dir] = append(out[f.dir], f)
		}
	}
	return out
}

// useCases returns the use cases of the module, one per folder internal/app/<noun>/features/<verb>/, with their files:
// the main file of each kind, and every file of each kind, the main one first and then its siblings by name.
func (m *module) useCases() []*useCase {
	byDir := map[string]*useCase{}
	var out []*useCase
	for _, dir := range m.dirs {
		if at := placeOf(dir); at.level == levelUseCase {
			uc := &useCase{dir: dir, noun: at.noun, verb: at.verb, files: map[kind]*goFile{},
				all: map[kind][]*goFile{}}
			byDir[dir] = uc
			out = append(out, uc)
		}
	}
	// The files come in the lexical order of the walk, where <verb>_in.go sorts before
	// <verb>_in_<topic>.go ('.' < '_').
	for _, f := range m.sources() {
		uc, ok := byDir[f.dir]
		if !ok || f.kind == kindUnknown {
			continue
		}
		uc.all[f.kind] = append(uc.all[f.kind], f)
		if !f.sibling() {
			uc.files[f.kind] = f
		}
	}
	return out
}

// moduleDir returns the folder of an import of internal/ of the module (internal/app/rule), or "". The checker
// names the packages of the module module/<folder>. Without a module path, an import is of the module when it
// holds /internal/.
func (m *module) moduleDir(importPath string) string {
	if rest, ok := strings.CutPrefix(importPath, "module/"); ok {
		return rest
	}
	if m.path != "" {
		rest, ok := strings.CutPrefix(importPath, m.path+"/")
		if !ok || (!strings.HasPrefix(rest, "internal/") && !strings.HasPrefix(rest+"/", examplesRoot)) {
			return ""
		}
		return rest
	}
	if _, rest, ok := strings.Cut(importPath, "/"+examplesRoot); ok {
		return examplesRoot + rest
	}
	if _, rest, ok := strings.Cut(importPath, "/internal/"); ok {
		return "internal/" + rest
	}
	return ""
}

// domainDir returns the folder of an import of a domain package (internal/app/rule), or "".
func (m *module) domainDir(importPath string) string {
	if dir := m.moduleDir(importPath); placeOf(dir).level == levelDomain {
		return dir
	}
	return ""
}

// symbols maps each top-level name of a package (not methods) to the file that declares it.
func symbols(files []*goFile) map[string]*goFile {
	out := map[string]*goFile{}
	for _, f := range files {
		for name := range decls(f.ast) {
			out[name] = f
		}
	}
	return out
}

// decls returns the top-level names of a file, functions without receiver included, as name -> func, type, const
// or var.
func decls(f *ast.File) map[string]string {
	out := map[string]string{}
	for _, d := range f.Decls {
		what := "func"
		if g, ok := d.(*ast.GenDecl); ok {
			what = strings.ToLower(g.Tok.String())
		}
		for _, id := range topLevelNames(d) {
			out[id.Name] = what
		}
	}
	return out
}

// topLevelNames returns the names a declaration adds to its package; methods and imports add none.
func topLevelNames(d ast.Decl) []*ast.Ident {
	var out []*ast.Ident
	switch d := d.(type) {
	case *ast.FuncDecl:
		if d.Recv == nil {
			out = append(out, d.Name)
		}
	case *ast.GenDecl:
		for _, s := range d.Specs {
			switch s := s.(type) {
			case *ast.TypeSpec:
				out = append(out, s.Name)
			case *ast.ValueSpec:
				out = append(out, s.Names...)
			}
		}
	}
	return out
}

// typeSpec returns the declaration of the type name in f, or nil.
func typeSpec(f *ast.File, name string) *ast.TypeSpec {
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.TYPE {
			for _, t := range typeSpecs(g) {
				if t.Name.Name == name {
					return t
				}
			}
		}
	}
	return nil
}

// funcDecl returns the function without receiver name in f, or nil.
func funcDecl(f *ast.File, name string) *ast.FuncDecl {
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == name {
			return fn
		}
	}
	return nil
}

// imports maps the local name of each import of f to its path; a dot import is under ".".
func imports(f *ast.File) map[string]string {
	out := map[string]string{}
	for _, s := range f.Imports {
		p := strings.Trim(s.Path.Value, `"`)
		name := packageName(p)
		if s.Name != nil {
			name = s.Name.Name
		}
		out[name] = p
	}
	return out
}

// packageName guesses the name of the package of an import path: its last element without a major version
// (gopkg.in/yaml.v3 is yaml, math/rand/v2 is rand).
func packageName(importPath string) string {
	p := versionSuffix.ReplaceAllString(importPath, "")
	return path.Base(p)
}

// importedAs returns the local name under which f imports the package of path p, or "".
func importedAs(f *ast.File, p string) string {
	for name, ip := range imports(f) {
		if ip == p {
			return name
		}
	}
	return ""
}

// localRefs returns the uses in f of top-level names that other files of its package declare. Names resolved in f
// itself (its own declarations, locals that shadow) are left out, and so are selectors, field names and keys of
// struct literals, which are not top-level names; the keys of a map literal are.
func (m *module) localRefs(f *goFile, syms map[string]*goFile) []ref {
	skip := map[*ast.Ident]bool{}
	var out []ref
	ast.Inspect(f.ast, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			skip[x.Sel] = true
		case *ast.CompositeLit:
			if m.structLiteral(x) {
				for _, e := range x.Elts {
					if kv, ok := e.(*ast.KeyValueExpr); ok {
						if id, ok := kv.Key.(*ast.Ident); ok {
							skip[id] = true
						}
					}
				}
			}
		case *ast.Field:
			for _, id := range x.Names {
				skip[id] = true
			}
		case *ast.FuncDecl:
			skip[x.Name] = true
		case *ast.TypeSpec:
			skip[x.Name] = true
		case *ast.ValueSpec:
			for _, id := range x.Names {
				skip[id] = true
			}
		case *ast.Ident:
			if skip[x] || x.Obj != nil {
				return true
			}
			if d, ok := syms[x.Name]; ok && d != f {
				out = append(out, ref{name: x.Name, node: x, decl: d})
			}
		}
		return true
	})
	return out
}

// structLiteral reports whether the composite literal lit builds a struct, so its keys are field names: by its
// type when the checker resolved it, else by the syntax of its type expression.
func (m *module) structLiteral(lit *ast.CompositeLit) bool {
	if tv, ok := m.typed().Types[lit]; ok && tv.Type != nil {
		_, isStruct := tv.Type.Underlying().(*types.Struct)
		return isStruct
	}
	switch lit.Type.(type) {
	case *ast.MapType, *ast.ArrayType:
		return false
	}
	return true
}

// typed returns the types of the sources of internal/. The module need not compile: the checker goes on after
// each error, and what does not resolve has no type.
func (m *module) typed() *types.Info {
	m.typesOnce.Do(func() {
		m.info = &types.Info{
			Types:      map[ast.Expr]types.TypeAndValue{},
			Defs:       map[*ast.Ident]types.Object{},
			Uses:       map[*ast.Ident]types.Object{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		imp := &sourceImporter{m: m, std: importer.ForCompiler(m.fset, "gc", nil), pkgs: m.compiled(),
			done: map[string]*types.Package{}, busy: map[string]bool{}}
		var dirs []string
		for dir := range imp.pkgs {
			dirs = append(dirs, dir)
		}
		sort.Strings(dirs)
		for _, dir := range dirs {
			imp.check(dir)
		}
	})
	return m.info
}

// Import resolves an import of the module from its sources, one of the standard library from the compiler, and
// any other as an empty package.
func (s *sourceImporter) Import(importPath string) (*types.Package, error) {
	if dir := s.m.moduleDir(importPath); s.pkgs[dir] != nil && !s.busy[dir] {
		return s.check(dir), nil
	}
	if first, _, _ := strings.Cut(importPath, "/"); !strings.Contains(first, ".") {
		if pkg, err := s.std.Import(importPath); err == nil {
			return pkg, nil
		}
	}
	pkg := types.NewPackage(importPath, packageName(importPath))
	pkg.MarkComplete()
	return pkg, nil
}

// check type-checks the package of the folder dir once. Its path is the folder, so a type tells its package by
// moduleDir.
func (s *sourceImporter) check(dir string) *types.Package {
	if pkg, ok := s.done[dir]; ok {
		return pkg
	}
	s.busy[dir] = true
	var files []*ast.File
	for _, f := range s.pkgs[dir] {
		files = append(files, f.ast)
	}
	conf := types.Config{Importer: s, Error: func(error) {}}
	pkg, _ := conf.Check("module/"+dir, s.m.fset, files, s.m.info)
	s.done[dir] = pkg
	s.busy[dir] = false
	return pkg
}

// domainStruct returns the exported struct of the domain t is, through aliases and pointers, as folder.Name, or
// "".
func (m *module) domainStruct(t types.Type) string {
	if t == nil {
		return ""
	}
	t = types.Unalias(t)
	for {
		p, ok := t.(*types.Pointer)
		if !ok {
			break
		}
		t = types.Unalias(p.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return ""
	}
	key := m.moduleDir(named.Obj().Pkg().Path()) + "." + named.Obj().Name()
	if m.domainStructs()[key] {
		return key
	}
	return ""
}

// domainStructs returns the exported structs of the domain files, as folder.Name.
func (m *module) domainStructs() map[string]bool {
	out := map[string]bool{}
	for _, f := range m.sources() {
		if f.kind != kindDomain {
			continue
		}
		for _, d := range f.ast.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.TYPE {
				continue
			}
			for _, t := range typeSpecs(g) {
				if _, isStruct := t.Type.(*ast.StructType); isStruct && t.Name.IsExported() {
					out[f.dir+"."+t.Name.Name] = true
				}
			}
		}
	}
	return out
}

// receiverOf returns the domain struct whose method fn is, as folder.Name, or "".
func (m *module) receiverOf(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	return m.domainStruct(m.typed().TypeOf(fn.Recv.List[0].Type))
}

// domainTypes returns, for each domain package, the types its domain files declare: the domain types of
// GOARCH-23 and GOARCH-33.
func (m *module) domainTypes() map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for dir, files := range m.packages() {
		if placeOf(dir).level != levelDomain {
			continue
		}
		out[dir] = map[string]bool{}
		for _, f := range files {
			if f.kind == kindDomain {
				for name, what := range decls(f.ast) {
					if what == "type" {
						out[dir][name] = true
					}
				}
			}
		}
	}
	return out
}

// camel turns a snake case stem into CamelCase: check_rule -> CheckRule, check -> Check.
func camel(stem string) string {
	var b strings.Builder
	for w := range strings.SplitSeq(stem, "_") {
		if w != "" {
			b.WriteString(strings.ToUpper(w[:1]))
			b.WriteString(w[1:])
		}
	}
	return b.String()
}
