package lint

import (
	"strings"
	"testing"
)

// A nested module is linted as an element of its own, for each instance with
// that instance's values, the implicit one included (LRM 23.4, 23.10): what is
// found is what is found with the module at the top level. With the default
// of P the assignments extend and the drivers do not overlap.
func TestNestedModulesAreLintedInTheirInstances(t *testing.T) {
	body := `module i #(parameter int P = 2) ();
  logic [P-1:0] v; logic signed [P-1:0] s; logic [3:0] n; logic [7:0] u, d; logic c;
  initial begin v = '1; s = '1; u = '1; end
  assign n = v;
  assign c = s < u;
  assign d[P-1:0] = v;
  assign d[7:4] = '1;
endmodule
`
	outer := "module top; int v, s, d; string u, n; initial begin v = 1; s = v; d = s; $display(d, u, n); end\n"
	rules := []string{"width-truncation", "width-extension", "sign-compare", "overlapping-drivers", "bitwise-op-mismatch", "unconnected-input"}
	run := func(src string) string {
		var out []string
		for _, r := range rules {
			for _, f := range findings(t, r, src) {
				out = append(out, r+": "+f)
			}
		}
		return strings.Join(out, "\n")
	}
	want := run(body + "module top;\n  i #(8) u ();\nendmodule\n")
	if !strings.Contains(want, "width-truncation: 8-bit value assigned to a 4-bit target") || !strings.Contains(want, "overlapping-drivers") ||
		strings.Contains(want, "width-extension") {
		t.Fatalf("at the top level: %s", want)
	}
	for name, src := range map[string]string{
		"instantiated":          outer + body + "i #(8) w ();\nendmodule\n",
		"twice":                 outer + body + "i #(8) w (), x ();\nendmodule\n",
		"in a block":            outer + body + "if (1) begin : g i #(8) w (); end\nendmodule\n",
		"implicit":              outer + body + "defparam i.P = 8;\nendmodule\n",
		"in a selected block":   outer + body + "if (0) begin : g i w (); end else begin : h i #(8) w (); end\nendmodule\n",
		"nested in an implicit": outer + "module mid;\n" + body + "defparam i.P = 8;\nendmodule\nendmodule\n",
	} {
		if got := run(src); got != want {
			t.Errorf("%s:\ngot\n%s\nwant\n%s", name, got, want)
		}
	}
	// With ports and no instance it has no values to lint it with.
	if got := run(outer + strings.Replace(body, "()", "(input logic a)", 1) + "endmodule\n"); got != "" {
		t.Errorf("no instance:\n%s", got)
	}
}
