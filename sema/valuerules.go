package sema

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// Many rules compare sizes and values: the items of an assignment pattern with
// the elements of its target (LRM 10.9), the members of a packed union with
// each other (LRM 7.3.1). Where one of the two rests on a parameter, each
// instance has values of its own (LRM 23.10), and what the defaults give may
// be wrong for all of them. So two passes share the work, as they do for enums
// (see openenum.go).
//
// CheckStatements and CheckNames judge where the code is written, instantiated
// or not, and report what is wrong whatever the parameters are. To tell, a rule
// that finds something with the defaults is asked again with parameters that
// have no value (Env.open). What it still finds rests on none of them.
//
// The elaborator has Instance.CheckValues apply the same rules with the values
// of an instance, a generate block or a specialization of a class, and report
// the rest.

// asker answers what a rule asks about expressions and types: with the values
// of the instance in, or those of the declarations if it is nil. quiet is for
// asking again what a reporting pass asks too (see Model.Query).
type asker struct {
	m     *Model
	in    *Instance
	quiet bool
}

func (a asker) Bind(s *Scope, e ast.Expr) (BoundExpr, []diag.Diagnostic) {
	switch {
	case a.in != nil:
		return a.in.Bind(s, e)
	case a.quiet:
		return a.m.Query(s, e)
	}
	return a.m.Bind(s, e)
}

func (a asker) BindAssign(s *Scope, target Type, e ast.Expr) (BoundExpr, []diag.Diagnostic) {
	switch {
	case a.in != nil:
		b := a.in.binder(s)
		defer b.evaluation()()
		r := b.bindAssign(target, e)
		return r, b.diags()
	case a.quiet:
		return a.m.QueryAssign(s, target, e)
	}
	return a.m.BindAssign(s, target, e)
}

func (a asker) Query(s *Scope, e ast.Expr) (BoundExpr, []diag.Diagnostic) {
	if a.in != nil {
		return a.in.Query(s, e)
	}
	return a.m.Query(s, e)
}

func (a asker) Eval(s *Scope, e ast.Expr) (Const, []diag.Diagnostic) {
	if a.in != nil {
		return a.in.Eval(s, e)
	}
	return a.m.Eval(s, e, nil)
}

func (a asker) TypeOf(sym *Symbol) (Type, []diag.Diagnostic) {
	if a.in != nil {
		return a.in.TypeOf(sym)
	}
	return a.m.TypeOf(sym)
}

// declType is the type of v, a variable declared in s or a member of a struct
// written there.
func (a asker) declType(s *Scope, v *ast.Variable) Type {
	if sym, ok := s.Own(v.Name); ok && (sym.Decl == ast.Node(v) || sym.Redeclared == ast.Node(v)) {
		t, _ := a.TypeOf(sym)
		return t
	}
	b := a.m.newBinder(s)
	if a.in != nil {
		b = a.in.binder(s)
		defer b.evaluation()()
	}
	return b.varType(&v.Type, v.UnpackedDims)
}

func (a asker) ResolveType(s *Scope, t *ast.Type) (Type, []diag.Diagnostic) {
	if a.in != nil {
		b := a.in.binder(s)
		defer b.evaluation()()
		r := b.resolveType(t)
		return r, b.diags()
	}
	return a.m.ResolveType(s, t)
}

// finder applies one rule with what an asker answers.
type finder func(a asker) []diag.Diagnostic

// undecided is an Instance in which no parameter that an instance or a
// specialization may give a value has one.
func (m *Model) undecided() *Instance { return m.NewInstance(&Env{open: true}) }

func (in *Instance) undecided() bool { return in.env != nil && in.env.open }

// whereWritten is what find finds with the defaults and would find with any
// other values.
func (m *Model) whereWritten(find finder, quiet bool) []diag.Diagnostic {
	found := find(asker{m: m, quiet: quiet})
	if len(found) == 0 {
		return nil // as nearly always
	}
	return m.Always(found, func(in *Instance) []diag.Diagnostic { return find(asker{m: m, in: in}) })
}

// Always is those of found, what find finds with some values of the parameters,
// that it finds with any.
func (m *Model) Always(found []diag.Diagnostic, find func(*Instance) []diag.Diagnostic) []diag.Diagnostic {
	always := find(m.undecided())
	return slices.DeleteFunc(found, func(d diag.Diagnostic) bool { return !finds(always, d) })
}

// finds reports whether ds has what d says, though maybe of other values.
func finds(ds []diag.Diagnostic, d diag.Diagnostic) bool {
	return slices.ContainsFunc(ds, func(o diag.Diagnostic) bool {
		return o.Code == d.Code && o.Clause == d.Clause && o.Form == d.Form && o.Range == d.Range
	})
}

// checking is the finder of a rule of a checker.
func checking(rule func(c *checker)) finder {
	return func(a asker) []diag.Diagnostic {
		c := &checker{m: a.m, in: a.in, quiet: a.quiet}
		rule(c)
		return c.set.Sorted()
	}
}

// naming is the finder of a rule of a nameChecker.
func naming(rule func(c *nameChecker)) finder {
	return func(a asker) []diag.Diagnostic {
		c := &nameChecker{m: a.m, in: a.in, quiet: a.quiet}
		rule(c)
		return c.set.Sorted()
	}
}

func (c *checker) ask() asker     { return asker{c.m, c.in, c.quiet} }
func (c *nameChecker) ask() asker { return asker{c.m, c.in, c.quiet} }

// whereWritten applies rule and reports what does not rest on a parameter.
func (c *checker) whereWritten(rule func(c *checker)) {
	c.set.AddAll(c.m.whereWritten(checking(rule), false))
}

// whereWritten is that of checker.
func (c *nameChecker) whereWritten(rule func(c *nameChecker)) {
	if c.suppress == 0 {
		c.set.AddAll(c.m.whereWritten(naming(rule), false))
	}
}

// aggregateWhereWritten reports what is wrong with the struct or union d
// whatever the parameters are. Of a union with members of three widths, which
// ones differ from the first can rest on a parameter though it is wrong with
// any: it is reported as it is found without the parameters, not with the
// defaults.
func (m *Model) aggregateWhereWritten(s *Scope, d ast.Decl) []diag.Diagnostic {
	find := naming(func(c *nameChecker) { c.aggregateRules(s, d) })
	if len(find(asker{m: m})) == 0 {
		return nil
	}
	return find(asker{m: m, in: m.undecided()})
}

func (c *nameChecker) aggregateWhereWritten(s *Scope, d ast.Decl) {
	if c.suppress == 0 {
		c.set.AddAll(c.m.aggregateWhereWritten(s, d))
	}
}

// judge is what find finds with the values of the instance, without what is
// reported where the code is written.
func (in *Instance) judge(find finder) []diag.Diagnostic {
	found := find(asker{m: in.m, in: in})
	if len(found) == 0 {
		return nil
	}
	said := in.m.whereWritten(find, true)
	return slices.DeleteFunc(found, func(d diag.Diagnostic) bool { return finds(said, d) })
}

// CheckValues reports what the instance's parameters decide is wrong with n,
// written in s: a declaration, an assignment, or an assertion (see
// above). Nothing that n holds is looked at but its own expressions.
func (in *Instance) CheckValues(s *Scope, n ast.Node, reach Reach) []diag.Diagnostic {
	if s == nil {
		return nil
	}
	switch n := n.(type) {
	case *ast.Call:
		// A generate index or parameter can pick a variable-size dimension
		// only in some instances (LRM 20.7.1, 27.4).
		// Bind a with clause as part of its call so that its iterator
		// shadows any outer name (LRM 7.12). Check its queries together.
		if n.With == nil && n.Constraints == nil {
			id, ok := n.Func.(*ast.Ident)
			if !ok || !sizeQueries[id.Name] || id.Name == "$bits" || len(n.Args) != 2 {
				return nil
			}
		}
		return in.judge(func(a asker) []diag.Diagnostic {
			_, ds := a.Query(s, n)
			var out []diag.Diagnostic
			for _, d := range ds {
				if d.Clause == "20.7.1" {
					out = append(out, d)
				}
			}
			return out
		})
	case *ast.Variable:
		var out []diag.Diagnostic
		switch unparen(n.InitialExpr).(type) {
		case *ast.AssignPattern:
			out = in.judge(checking(func(c *checker) { c.patternInit(s, n) }))
		case *ast.Streaming:
			out = in.judge(checking(func(c *checker) { c.streamValue(s, n, reach) }))
		}
		if n.IsRandC {
			out = append(out, in.judge(checking(func(c *checker) { c.randcType(s, n) }))...)
		}
		if len(n.UnpackedDims) > 0 && IsInvalid((asker{m: in.m, in: in}).declType(s, n)) {
			out = append(out, in.judge(naming(func(c *nameChecker) { c.sizeBound(s, n.UnpackedDims) }))...)
		}
		return out
	case *ast.Arg:
		return in.checkSize(s, n.UnpackedDims)
	case *ast.Typedef:
		return in.checkSize(s, n.UnpackedDims)
	case *ast.ContinuousAssign:
		var out []diag.Diagnostic
		for i := range n.Assigns {
			a := &n.Assigns[i]
			out = append(out, in.checkPatternAssign(s, a.LHS, a.RHS)...)
			if streams(a.LHS, a.RHS) {
				out = append(out, in.judge(checking(func(c *checker) { c.continuousStream(s, a, reach) }))...)
			}
		}
		return out
	case *ast.Assign:
		if n.LHS == nil {
			return nil
		}
		if streams(n.LHS, n.RHS) {
			return in.judge(checking(func(c *checker) { c.streamStatement(s, n, reach) }))
		}
		switch unparen(n.RHS).(type) {
		case *ast.AssignPattern:
			if n.Op == "=" || n.Op == "<=" {
				return in.checkPatternAssign(s, n.LHS, n.RHS)
			}
		case *ast.Concat:
			return in.judge(checking(func(c *checker) { c.concatAssign(s, n) }))
		}
	case *ast.Struct, *ast.Union:
		return in.checkAggregate(s, n.(ast.Decl))
	case *ast.Alias:
		return in.judge(naming(func(c *nameChecker) { c.aliasWidths(s, n) }))
	case *ast.GateInstantiation:
		var out []diag.Diagnostic
		for i := range n.Instances {
			if g := &n.Instances[i]; len(g.UnpackedDims) == 1 {
				out = append(out, in.judge(naming(func(c *nameChecker) { c.gateArrayWidths(s, g) }))...)
			}
		}
		return out
	case *ast.ConstraintUnique:
		return in.judge(checking(func(c *checker) { c.uniqueOperands(s, n) }))
	case *ast.ConstraintForeach:
		return in.judge(checking(func(c *checker) { c.foreachVars(s, n) }))
	case *ast.Foreach:
		return in.judge(checking(func(c *checker) { c.foreachDims(s, n.Array, n.Vars, n.Pos()) }))
	case *ast.PathDecl:
		return in.judge(naming(func(c *nameChecker) { c.parallelPath(s, n) }))
	case *ast.SequenceDecl:
		return in.judge(naming(func(c *nameChecker) { c.sequenceConstants(s, n.Body, portNames(n.Ports)) }))
	case *ast.PropertyDecl:
		return in.judge(naming(func(c *nameChecker) { c.sequenceConstants(s, n.Body, portNames(n.Ports)) }))
	case *ast.ConcurrentAssert:
		if n.Spec != nil {
			return in.judge(naming(func(c *nameChecker) { c.sequenceConstants(s, n.Spec, nil) }))
		}
	}
	return nil
}

func (in *Instance) checkPatternAssign(s *Scope, lhs, rhs ast.Expr) []diag.Diagnostic {
	if _, ok := unparen(rhs).(*ast.AssignPattern); !ok || lhs == nil {
		return nil
	}
	return in.judge(checking(func(c *checker) { c.patternAssign(s, lhs, rhs) }))
}

// checkSize is CheckValues for the unpacked dimensions of a declaration.
func (in *Instance) checkSize(s *Scope, dims []ast.Dim) []diag.Diagnostic {
	if len(dims) == 0 {
		return nil
	}
	return in.judge(naming(func(c *nameChecker) { c.sizeBound(s, dims) }))
}

// checkAggregate is CheckValues for a struct or union. One union whose members
// differ in width is one mistake, whichever members the values show it for.
func (in *Instance) checkAggregate(s *Scope, d ast.Decl) []diag.Diagnostic {
	if own, ok := in.m.ScopeOf(d); ok {
		s = own // an enum is written in it
	}
	found := naming(func(c *nameChecker) { c.aggregateRules(s, d) })(asker{m: in.m, in: in})
	if len(found) == 0 {
		return nil
	}
	said := in.m.aggregateWhereWritten(s, d)
	widths := slices.ContainsFunc(said, func(d diag.Diagnostic) bool { return d.Clause == "7.3.1" })
	return slices.DeleteFunc(found, func(d diag.Diagnostic) bool {
		return d.Clause == "7.3.1" && widths || finds(said, d)
	})
}
