package preprocessor

import (
	"slices"
	"testing"
)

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

// Text after a directive that takes no argument is source like any other, and a
// single `" closes the string it opened even with two quotes after it.
func TestDirectiveLeftovers(t *testing.T) {
	for src, want := range map[string][]string{
		"`resetall zz":                                                               {"zz"},
		"`celldefine zz\n`endcelldefine y":                                           {"zz", "y"},
		"`delay_mode_path zz\n`default_decay_time 10\ny":                             {"zz", "y"}, // the optional directives of Annex E
		"`begin_keywords \"1800-2017\"\n`end_keywords z":                             {"z"},
		"`pragma protect data_block\nQUJD==\n%% (\n`pragma protect end_protected\ny": {"y"}, // encrypted text is not source (LRM 34.4)
		"`define M `\"a`\"\"\"\n`M":                                                  {`"a"`, `""`},
	} {
		toks, _ := Preprocess("c.sv", src, nil)
		var got []string
		for _, tok := range toks {
			if tok.Text != "" {
				got = append(got, tok.Text)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", src, got, want)
		}
	}
}
