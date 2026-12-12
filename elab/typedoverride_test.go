package elab

import "testing"

// An override is converted to the type the parameter has in the instance being
// made, not the one its definition's defaults give.
func TestOverrideTypeUsesInstanceValues(t *testing.T) {
	for name, c := range map[string]struct{ child, inst, param, want string }{
		"no default": {
			"parameter int N, parameter int P [N-1:0] = '{N{1}}", ".N(3), .P('{1, 2, 3})", "P",
			"'{32'sh00000001, 32'sh00000002, 32'sh00000003}",
		},
		"other size": {
			"parameter int N = 1, parameter int P [N-1:0] = '{N{1}}", ".N(3), .P('{1, 2, 3})", "P",
			"'{32'sh00000001, 32'sh00000002, 32'sh00000003}",
		},
		"narrower default": {
			"parameter int W = 4, parameter bit [W-1:0] X = '0", ".W(12), .X(12'hfff)", "X",
			"12'hfff",
		},
		"type parameter": {
			"parameter type T = byte, parameter T V = 0", ".T(int), .V(1000)", "V",
			"32'sh000003e8",
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := mustElab(t, "module child #("+c.child+") ();\nendmodule\nmodule top;\n  child #("+c.inst+") u ();\nendmodule\n", Options{})
			if got := paramStr(d.Find("top.u"), c.param); got != c.want {
				t.Errorf("%s = %s, want %s", c.param, got, c.want)
			}
		})
	}
}

func TestDefparamTypeUsesInstanceValues(t *testing.T) {
	d := mustElab(t, `module child #(parameter int W = 4, parameter bit [W-1:0] X = '0) ();
endmodule
module top;
  child u ();
  defparam u.W = 12;
  defparam u.X = 12'hfff;
endmodule
`, Options{})
	if got := paramStr(d.Find("top.u"), "X"); got != "12'hfff" {
		t.Errorf("X = %s", got)
	}
}
