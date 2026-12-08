package preprocessor

import "testing"

// IEEE 1800-2023 conditions: operators over which names are defined.
func TestIfdefExpressions(t *testing.T) {
	for cond, want := range map[string]bool{
		"(A)": true, "(N)": false, "(!N)": true, "(!!A)": true,
		"(A && B)": true, "(A && N)": false, "(N || A)": true, "(N || N)": false,
		"(N || A && B)": true, "(A || N && N)": true, "((A || N) && N)": false,
		"(N -> N)": true, "(A -> N)": false, "(A <-> B)": true, "(A <-> N)": false,
		"(N -> N -> N)": true,
	} {
		toks, errs := Preprocess("c.sv", "`define A\n`define B\n`ifdef "+cond+"\nyes\n`else\nno\n`endif", nil)
		if len(errs) != 0 || len(toks) == 0 {
			t.Fatalf("%s: %v", cond, errs)
		}
		if got := toks[0].Text == "yes"; got != want {
			t.Errorf("%s = %v, want %v", cond, got, want)
		}
	}
}
