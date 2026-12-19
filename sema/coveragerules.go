package sema

import (
	"strconv"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// instanceOptions and typeOptions are the names of LRM Table 19-1 and 19-2.
var instanceOptions = map[string]bool{
	"name": true, "weight": true, "goal": true, "comment": true, "at_least": true, "auto_bin_max": true,
	"cross_num_print_missing": true, "detect_overlap": true, "per_instance": true, "get_inst_coverage": true,
	"cross_retain_auto_bins": true,
}

var typeOptions = map[string]bool{
	"weight": true, "goal": true, "comment": true, "strobe": true, "merge_instances": true, "distribution": true,
}

// coverageRules checks a covergroup against LRM chapter 19: option names,
// constant bin counts, default bins that are not ignored, crosses of at least
// two items, and a covergroup that extends one the base class has.
func (c *nameChecker) coverageRules(s *Scope, n *ast.Covergroup) {
	if c.suppress > 0 || s == nil {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	if n.Extends != "" {
		if cs := enclosingClass(s); cs != nil {
			if _, found := c.m.inheritedMember(cs, n.Name, 0, nil); !found {
				add("19.4.1", n.Pos(), "covergroup extends "+n.Name+", but no base class has one")
			}
		}
	}
	ast.Inspect(n, func(x ast.Node) bool {
		switch v := x.(type) {
		case *ast.CoverOption:
			switch {
			case v.Type && !typeOptions[v.Name]:
				add("19.7.1", v.Pos(), v.Name+" is not a type_option")
			case !v.Type && !instanceOptions[v.Name]:
				add("19.7", v.Pos(), v.Name+" is not an option")
			}
		case *ast.CoverBin:
			if v.Size != nil && c.nonConstant(s, v.Size, nil) {
				add("19.5.1.2", v.Size.Pos(), "the number of bins is a constant expression")
			}
			if v.Keyword == "ignore_bins" && (v.Kind == "default" || v.Kind == "default sequence") {
				add("19.5.5", v.Pos(), "ignore_bins has no default bin")
			}
		case *ast.CoverCross:
			if len(v.Items) < 2 {
				add("19.6", v.Pos(), "a cross has at least two coverpoints")
			}
		}
		return true
	})
}

// covergroupOfType is the covergroup a type name denotes, or nil.
func covergroupOfType(s *Scope, t *ast.Type) *ast.Covergroup {
	if s == nil || !namesUserType(t) {
		return nil
	}
	if sym := s.Lookup(t.Name).Symbol; sym != nil && sym.Kind == SymCovergroup {
		cg, _ := sym.Decl.(*ast.Covergroup)
		return cg
	}
	return nil
}

var covergroupMethods = map[string]bool{
	"sample": true, "get_coverage": true, "get_inst_coverage": true, "start": true, "stop": true, "set_inst_name": true,
}

// covergroupNew checks the arguments of "cg c = new(...)" against the
// covergroup's formals (LRM 19.4).
func (c *nameChecker) covergroupNew(s *Scope, v *ast.Variable) {
	cg := covergroupOfType(s, &v.Type)
	if cg == nil || c.suppress > 0 {
		return
	}
	n, ok := unparen(v.InitialExpr).(*ast.New)
	if !ok {
		return
	}
	required := 0
	for _, p := range cg.Ports {
		if p.DefaultExpr == nil {
			required++
		}
	}
	if len(n.Args) > len(cg.Ports) || len(n.Args) < required {
		c.set.Add(diag.Diagnostic{Code: diag.CodeArgumentCount, Clause: "19.3", Severity: diag.Error, Range: n.Pos(),
			Message: "covergroup " + cg.Name + " takes " + strconv.Itoa(len(cg.Ports)) + " argument(s), not " + strconv.Itoa(len(n.Args)) + ""})
	}
}

// covergroupCall checks "c.method(args)" on a covergroup instance (LRM 19.8).
func (c *checker) covergroupCall(s *Scope, call *ast.Call) {
	m, ok := call.Func.(*ast.MemberSelect)
	if !ok || s == nil {
		return
	}
	id, ok := m.X.(*ast.Ident)
	if !ok {
		return
	}
	sym := s.Lookup(id.Name).Symbol
	if sym == nil {
		return
	}
	v, ok := sym.Decl.(*ast.Variable)
	if !ok {
		return
	}
	cg := covergroupOfType(s, &v.Type)
	if cg == nil {
		return
	}
	if !covergroupMethods[m.Member] {
		c.errorf(diag.CodeInvalidExpression, "19.8", m.Pos(), "a covergroup has no method %q", m.Member)
		return
	}
	if m.Member == "sample" && cg.Event == nil {
		if len(call.Args) != len(cg.SamplePorts) {
			c.errorf(diag.CodeArgumentCount, "19.8.1", call.Pos(), "sample takes %d argument(s), not %d", len(cg.SamplePorts), len(call.Args))
		}
	}
}
