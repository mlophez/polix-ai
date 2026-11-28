package architecture

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// GOARCH-56: in the reference module the logic of a use case only composes functions of the domain, as a pipeline
// in the monad of the error: a logic file declares only functions, and the body of each is bindings x, err := f(a)
// of one call to a function or a method of a domain, checks if err != nil whose only statement returns the zero
// values and that error, and a final return. The arguments and the receiver of a call are parameters or results of
// earlier steps.
func TestGOARCH56(t *testing.T) {
	checkRule(t, checkLogicComposes,
		"examples/code/internal/app/demo/features/rule/rule_logic.go:11: declares a const: a logic file declares only "+
			"the functions that compose the domain",
		"examples/code/internal/app/demo/features/rule/rule_logic.go:15: an if that is no check of the error of a step",
		"examples/code/internal/app/demo/features/rule/rule_logic.go:18: calls strings.TrimSpace, which is no "+
			"function of a domain",
		"examples/code/internal/app/demo/features/rule/rule_logic.go:19: passes `clean + \"!\"`, which is no parameter "+
			"nor result of a step",
		"examples/code/internal/app/demo/features/rule/rule_logic.go:21: the check of an error returns the zero values "+
			"and the error err, nothing else",
		"examples/code/internal/app/demo/features/rule/rule_logic.go:23: a step that is no binding of one call")
	checkAccepts(t, checkLogicComposes, "build_logic.go")
}

// checkLogicComposes reports what the logic files of the reference module hold besides the composition of the
// functions of the domain.
func checkLogicComposes(m *module) []string {
	info := m.typed()
	var out []string
	for _, f := range m.sources() {
		if f.kind != kindLogic || !strings.HasPrefix(f.dir+"/", examplesApp) {
			continue
		}
		for _, d := range f.ast.Decls {
			switch d := d.(type) {
			case *ast.GenDecl:
				if d.Tok != token.IMPORT {
					out = append(out, fmt.Sprintf("%s: declares a %s: a logic file declares only the functions that "+
						"compose the domain", m.pos(f, d), d.Tok))
				}
			case *ast.FuncDecl:
				out = append(out, m.pipeline(f, d, info)...)
			}
		}
	}
	return out
}

// pipeline reports the statements of the function fn that are no step of a composition: a binding of one call of
// the domain, a check of its error, or the final return.
func (m *module) pipeline(f *goFile, fn *ast.FuncDecl, info *types.Info) []string {
	if fn.Recv != nil {
		return []string{fmt.Sprintf("%s: %s is a method: a logic file declares only functions", m.pos(f, fn),
			fn.Name.Name)}
	}
	if fn.Body == nil {
		return nil
	}
	bound := map[string]bool{}
	for _, p := range fn.Type.Params.List {
		for _, n := range p.Names {
			bound[n.Name] = true
		}
	}
	var out []string
	for i, s := range fn.Body.List {
		switch s := s.(type) {
		case *ast.AssignStmt:
			out = append(out, m.binding(f, s, bound, info)...)
		case *ast.IfStmt:
			out = append(out, m.errCheck(f, s, bound, info)...)
		case *ast.ReturnStmt:
			if i != len(fn.Body.List)-1 {
				out = append(out, m.pos(f, s)+": a return before the last step")
			}
			for _, r := range s.Results {
				if c, ok := r.(*ast.CallExpr); ok {
					out = append(out, m.domainCall(f, c, bound, info)...)
				} else if !isNil(r) && !isBound(r, bound) {
					out = append(out, fmt.Sprintf("%s: returns `%s`, which is no result of a step", m.pos(f, r),
						m.text(r)))
				}
			}
		default:
			out = append(out, fmt.Sprintf("%s: a step that is no binding of one call, no check of its error and no "+
				"return: the logic only composes the domain", m.pos(f, s)))
		}
	}
	return out
}

// binding reports the assignment s unless it binds new names to one call of the domain, and binds them.
func (m *module) binding(f *goFile, s *ast.AssignStmt, bound map[string]bool, info *types.Info) []string {
	c, ok := oneCall(s)
	if !ok {
		return []string{fmt.Sprintf("%s: a step that is no binding of one call, x, err := f(a): the logic only "+
			"composes the domain", m.pos(f, s))}
	}
	out := m.domainCall(f, c, bound, info)
	for _, l := range s.Lhs {
		if id, ok := l.(*ast.Ident); ok && id.Name != "_" {
			bound[id.Name] = true
		}
	}
	return out
}

// errCheck reports the if s unless it is the check of the error of a step: if err != nil, or if err := f(a);
// err != nil, with no else, whose only statement returns the zero values and that error.
func (m *module) errCheck(f *goFile, s *ast.IfStmt, bound map[string]bool, info *types.Info) []string {
	var out []string
	scope := bound
	if s.Init != nil {
		scope = map[string]bool{}
		for k := range bound {
			scope[k] = true
		}
		init, ok := s.Init.(*ast.AssignStmt)
		if !ok {
			return []string{m.pos(f, s) + ": an if that is no check of the error of a step"}
		}
		out = append(out, m.binding(f, init, scope, info)...)
	}
	cond, ok := s.Cond.(*ast.BinaryExpr)
	errID, isID := ast.Expr(nil), false
	if ok {
		errID = cond.X
		_, isID = cond.X.(*ast.Ident)
	}
	if !ok || cond.Op != token.NEQ || !isID || !isNil(cond.Y) || !scope[m.text(errID)] || s.Else != nil {
		return append(out, fmt.Sprintf("%s: an if that is no check of the error of a step, if err != nil: a "+
			"condition is a rule, which belongs to the domain", m.pos(f, s)))
	}
	var ret *ast.ReturnStmt
	if len(s.Body.List) == 1 {
		ret, _ = s.Body.List[0].(*ast.ReturnStmt)
	}
	if ret == nil || len(ret.Results) == 0 || m.text(ret.Results[len(ret.Results)-1]) != m.text(errID) ||
		!allZero(ret.Results[:len(ret.Results)-1]) {
		at := ast.Node(s.Body)
		if len(s.Body.List) > 0 {
			at = s.Body.List[0]
		}
		out = append(out, fmt.Sprintf("%s: the check of an error returns the zero values and the error %s, nothing "+
			"else", m.pos(f, at), m.text(errID)))
	}
	return out
}

// domainCall reports the call c unless it calls a function or a method of a domain with parameters or results of
// earlier steps, a receiver included.
func (m *module) domainCall(f *goFile, c *ast.CallExpr, bound map[string]bool, info *types.Info) []string {
	var out []string
	var id *ast.Ident
	switch fun := c.Fun.(type) {
	case *ast.Ident:
		id = fun
	case *ast.SelectorExpr:
		id = fun.Sel
		if _, isPkg := info.Uses[identOf(fun.X)].(*types.PkgName); !isPkg && !isBound(fun.X, bound) {
			out = append(out, fmt.Sprintf("%s: calls a method of `%s`, which is no parameter nor result of a step",
				m.pos(f, c), m.text(fun.X)))
		}
	}
	fn, ok := info.Uses[id].(*types.Func)
	if id == nil || !ok || fn.Pkg() == nil || placeOf(m.moduleDir(fn.Pkg().Path())).level != levelDomain {
		out = append(out, fmt.Sprintf("%s: calls %s, which is no function of a domain: the logic only composes "+
			"the policies and operations of the domain", m.pos(f, c), m.text(c.Fun)))
	}
	for _, a := range c.Args {
		if !isBound(a, bound) {
			out = append(out, fmt.Sprintf("%s: passes `%s`, which is no parameter nor result of a step: the logic "+
				"only passes values on", m.pos(f, a), m.text(a)))
		}
	}
	return out
}

// text renders the expression e as written.
func (m *module) text(e ast.Expr) string {
	return types.ExprString(e)
}

// oneCall returns the call of an assignment that defines names with one call, x, err := f(a).
func oneCall(s *ast.AssignStmt) (*ast.CallExpr, bool) {
	if s.Tok != token.DEFINE || len(s.Rhs) != 1 {
		return nil, false
	}
	c, ok := s.Rhs[0].(*ast.CallExpr)
	return c, ok
}

// identOf returns e as an identifier, or nil.
func identOf(e ast.Expr) *ast.Ident {
	id, _ := e.(*ast.Ident)
	return id
}

// isBound reports whether e is the name of a parameter or of a result of an earlier step.
func isBound(e ast.Expr, bound map[string]bool) bool {
	id, ok := e.(*ast.Ident)
	return ok && bound[id.Name]
}

// isNil reports whether e is the identifier nil.
func isNil(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "nil"
}

// allZero reports whether every expression is a zero value: an empty composite literal, nil, false, "" or 0.
func allZero(es []ast.Expr) bool {
	for _, e := range es {
		switch e := e.(type) {
		case *ast.CompositeLit:
			if len(e.Elts) > 0 {
				return false
			}
		case *ast.Ident:
			if e.Name != "nil" && e.Name != "false" {
				return false
			}
		case *ast.BasicLit:
			if e.Value != `""` && e.Value != "0" {
				return false
			}
		default:
			return false
		}
	}
	return true
}
