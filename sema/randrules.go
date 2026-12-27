package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// randRules checks the random variables and constraints of a class against
// LRM chapter 18: a variable is not both rand and randc, randc is integral, a
// constraint prototype is defined, only random variables are ordered or have
// their soft constraints disabled, and the expressions of a constraint use
// operands and calls the constraint language allows.
func (c *checker) randRules(cs *Scope, cl *ast.Class) {
	rand := map[string]bool{}
	member := map[string]bool{}
	for _, d := range cl.Body {
		switch n := d.(type) {
		case *ast.Variable:
			member[canonName(n.Name)] = true
			if n.IsRand || n.IsRandC {
				rand[canonName(n.Name)] = true
			}
			if n.IsRand && n.IsRandC {
				c.errorf(diag.CodeClassRule, "18.4", n.Pos(), "%q is both rand and randc", n.Name)
			}
			if n.IsRandC && cs != nil {
				c.whereWritten(func(c *checker) { c.randcType(cs, n) })
			}
		case *ast.Function:
			if (n.Name == "pre_randomize" || n.Name == "post_randomize") && n.Scope == "" && n.ReturnType.Name != "" && n.ReturnType.Name != "void" {
				c.errorf(diag.CodeClassRule, "18.6.2", n.Pos(), "%s returns void", n.Name)
			}
		}
	}
	if cs == nil {
		return
	}
	notRand := func(e ast.Expr) (string, bool) {
		id, ok := e.(*ast.Ident)
		if !ok || rand[canonName(id.Name)] || !member[canonName(id.Name)] {
			return "", false
		}
		return id.Name, true
	}
	for _, d := range cl.Body {
		con, ok := d.(*ast.Constraint)
		if !ok {
			continue
		}
		for _, it := range con.Items {
			ast.Inspect(it, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.ConstraintDisableSoft:
					if v, bad := notRand(n.X); bad {
						c.errorf(diag.CodeClassRule, "18.5.13.2", n.Pos(), "%q is not a random variable", v)
					}
				case *ast.ConstraintSolve:
					for _, list := range [][]ast.Expr{n.Solve, n.Before} {
						for _, e := range list {
							if v, bad := notRand(e); bad {
								c.errorf(diag.CodeClassRule, "18.5.9", e.Pos(), "%q is not a random variable, so it cannot be ordered", v)
							}
						}
					}
				case *ast.ConstraintUnique:
					c.uniqueOperands(cs, n)
				case *ast.ConstraintForeach:
					c.foreachVars(cs, n)
				case *ast.Dist:
					for i := range n.Items {
						if lit, ok := n.Items[i].Weight.(*ast.Literal); ok && lit.Kind == ast.LitReal {
							c.errorf(diag.CodeClassRule, "18.5.3", lit.Pos(), "a dist weight is integral")
						}
					}
				case *ast.Call:
					c.constraintCall(cs, n)
				}
				return true
			})
		}
	}
}

// randcType checks that the randc variable n is of an integral type (LRM
// 18.4.2).
func (c *checker) randcType(cs *Scope, n *ast.Variable) {
	t, _ := c.ask().ResolveType(cs, &n.Type)
	if t == nil || IsInvalid(t) || unknownType(t) || isTypeParam(Resolve(t)) || len(n.UnpackedDims) != 0 || IsIntegral(t) {
		return
	}
	c.errorf(diag.CodeClassRule, "18.4.2", n.Pos(), "randc variable %q is %s, but randc takes an integral type", n.Name, t)
}

// uniqueOperands reports a unique list that mixes a real with other types: the
// members must be of equivalent types (LRM 18.5.5).
func (c *checker) uniqueOperands(cs *Scope, n *ast.ConstraintUnique) {
	reals, others := 0, 0
	for _, e := range n.Exprs {
		if _, isRange := e.(*ast.ValueRange); isRange {
			others++
			continue
		}
		x, _ := c.m.Query(cs, e)
		if x == nil || unknownType(x.Type()) || IsInvalid(x.Type()) || isTypeParam(Resolve(x.Type())) {
			return
		}
		if IsReal(x.Type()) {
			reals++
		} else {
			others++
		}
	}
	if reals > 0 && others > 0 {
		c.errorf(diag.CodeClassRule, "18.5.4", n.Pos(), "the members of a unique list have equivalent types")
	}
}

// foreachVars reports a constraint foreach with more loop variables than the
// array has dimensions (LRM 18.5.8).
func (c *checker) foreachVars(cs *Scope, n *ast.ConstraintForeach) {
	c.foreachDims(cs, n.Array, n.Vars, n.Pos())
}

// foreachDims reports a foreach with more loop variables than the array has
// dimensions, over something that is not an array, or with a variable named as
// the array (LRM 12.7.3).
func (c *checker) foreachDims(cs *Scope, array ast.Expr, vars []string, at ast.Position) {
	if array == nil {
		return
	}
	if id := rootIdent(array); id != nil {
		for _, v := range vars {
			if sameName(v, id.Name) {
				c.errorf(diag.CodeClassRule, "12.7.3", at, "foreach variable %q has the name of the array", v)
			}
		}
	}
	n := struct {
		Array ast.Expr
		Vars  []string
	}{array, vars}
	pos := at
	x, _ := c.m.Query(cs, n.Array)
	if x == nil || unknownType(x.Type()) || IsInvalid(x.Type()) {
		return
	}
	dims := 0
	for t := Resolve(x.Type()); dims <= len(n.Vars); dims++ {
		switch a := t.(type) {
		case *UnpackedArray:
			t = Resolve(a.Elem)
		case *DynamicArray:
			t = Resolve(a.Elem)
		case *Queue:
			t = Resolve(a.Elem)
		case *AssocArray:
			t = Resolve(a.Elem)
		case *PackedArray:
			t = Resolve(a.Elem)
		case *Integral:
			if !a.HasRange {
				if len(n.Vars) > dims {
					c.errorf(diag.CodeClassRule, "12.7.3", pos, "foreach names %d index variables, but %s has %d dimensions", len(n.Vars), x.Type(), dims)
				}
				return
			}
			t = typeBit // a vector's bits
		case *TypeParam:
			return // each type it may be has dimensions of its own
		default:
			if t == String {
				t = typeBit
				continue
			}
			if len(n.Vars) > dims {
				c.errorf(diag.CodeClassRule, "18.5.7.1", pos, "foreach names %d index variables, but the array has %d dimensions", len(n.Vars), dims)
			}
			return
		}
	}
}

// constraintCall checks a call inside a constraint: only a function that does
// not have output or ref arguments can be called (LRM 18.5.11).
func (c *checker) constraintCall(cs *Scope, n *ast.Call) {
	id, ok := n.Func.(*ast.Ident)
	if !ok {
		return
	}
	sym := cs.Lookup(id.Name).Symbol
	if sym == nil {
		return
	}
	switch f := sym.Decl.(type) {
	case *ast.Task:
		c.errorf(diag.CodeClassRule, "18.5.11", n.Pos(), "a constraint calls functions, but %q is a task", id.Name)
	case *ast.Function:
		for i := range f.Args {
			if d := f.Args[i].Direction; d == ast.DirOutput || d == ast.DirInout || d == ast.DirRef {
				c.errorf(diag.CodeClassRule, "18.5.11", n.Pos(), "function %q has %s argument %q, so a constraint cannot call it", id.Name, d, f.Args[i].Name)
				return
			}
		}
	}
}
