package parser

import "testing"

// ParseExpr and ParseStmt read "*)" after "@" or "@(" as "*" and ")" like Parse
// does (LRM A.6.5), and neither panics on what that leaves unbalanced.
func TestEntryPointsSplitSpacedStar(t *testing.T) {
	for _, src := range []string{"$rose(a, @*)", "$past(a, 1, 1, @*) == a", "$rose(a, @( *))"} {
		toks, _ := lexExpr(src)
		e, errs := ParseExpr(toks)
		if e == nil {
			t.Errorf("%q: nil tree", src)
		}
		if len(errs) != 1 || errs[0].Clause != "16.9.3" {
			t.Errorf("%q: want one 16.9.3 error, got %+v", src, errs)
		}
	}
	for _, src := range []string{"@( *) y = a;", "@(* ) y = a;", "@( * ) y = a;"} {
		toks, _ := lexExpr(src)
		if _, errs := ParseStmt(toks); len(errs) != 0 {
			t.Errorf("%q: %+v", src, errs)
		}
	}
	for _, src := range []string{"@*) y = a;", "@(*", "( *)", "@*)", "$rose(@*", "@( *"} {
		toks, _ := lexExpr(src)
		ParseExpr(toks)
		ParseStmt(toks)
	}
}
