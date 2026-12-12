package lint

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

func init() {
	Register(Rule{
		Name:     "case-type",
		Clause:   "12.5, 11.4.13",
		Doc:      "a case or inside item whose type differs from the expression it is compared with, so one is silently converted to the other",
		Severity: diag.Hint,
		Check:    checkCaseType,
	})
	Register(Rule{
		Name:     "case-redundant-default",
		Clause:   "12.5.3",
		Doc:      "a unique or priority case with a default item, though the qualifier says the items cover every value",
		Severity: diag.Info,
		Check:    checkRedundantDefault,
	})
}

// checkCaseType reports a case item, or an item of an inside set, whose type
// differs from the expression it is compared with: both are extended to the
// wider and compared (LRM 12.5, 11.4.13), so "case (state) 3'd5:" against a
// 2-bit state never matches and an item of another enum type compares
// numbers, not names. It follows slang's case-type: an item whose value fits
// the expression's width, or the other way round, is fine, but unlike an
// operator a difference of signedness counts, since no other rule reports
// it. A range is checked at its bounds, a tolerance range "[v +/- t]" at v;
// "$" and unpacked arrays are left alone, as is case matches.
func checkCaseType(c *Context) {
	eachNode(c, func(w *operandWalker, n ast.Node) {
		switch n := n.(type) {
		case *ast.Case:
			if n.Matches || n.Subject == nil || !w.first(n) {
				return
			}
			kind := "case item"
			if n.Inside {
				kind = "inside item"
			}
			m := w.member(n.Subject, kind)
			for _, it := range n.Items {
				for _, e := range it.Exprs {
					m(e, n.Inside)
				}
			}
		case *ast.Inside:
			if !w.first(n) {
				return
			}
			m := w.member(n.X, "inside item")
			for _, e := range n.Ranges {
				m(e, true)
			}
		}
	})
}

// member binds the expression items are compared with and returns what checks
// one item; ranges says whether the item may be a value range.
func (w *operandWalker) member(subject ast.Expr, kind string) func(e ast.Expr, ranges bool) {
	subj, ds := w.query(subject)
	if len(ds) != 0 {
		return func(ast.Expr, bool) {}
	}
	st := subj.Type()
	var check func(e ast.Expr, ranges bool)
	check = func(e ast.Expr, ranges bool) {
		if r, ok := e.(*ast.ValueRange); ok && ranges {
			check(r.Lo, false)
			if r.Tolerance == "" {
				check(r.Hi, false)
			}
			return
		}
		if lit, ok := e.(*ast.Literal); ok && lit.Kind == ast.LitUnbounded {
			return
		}
		if w.seen[e.Pos()] {
			return
		}
		item, ds := w.query(e)
		if len(ds) != 0 {
			return
		}
		if it := item.Type(); w.mismatch(item, subj, it, st, true) {
			w.seen[e.Pos()] = true
			w.c.Report(e.Pos(), "%s of type %s differs from the type %s it is compared with", kind, it, st)
		}
	}
	return check
}

// checkRedundantDefault reports a default item in a unique or priority case:
// the qualifier asserts that some item matches every value (LRM 12.5.3), so
// the default is either never taken or hides the violation the qualifier
// would report. unique0 asserts no such thing.
func checkRedundantDefault(c *Context) {
	eachNode(c, func(w *operandWalker, n ast.Node) {
		cs, ok := n.(*ast.Case)
		if !ok || (cs.Qualifier != "unique" && cs.Qualifier != "priority") || !w.first(cs) {
			return
		}
		for _, it := range cs.Items {
			if it.Default {
				w.seen[cs.Pos()] = true
				w.c.Report(cs.Pos(), "%s %s has a default item, though %s says the items cover every value", cs.Qualifier, caseKeyword(cs), cs.Qualifier)
				return
			}
		}
	})
}
