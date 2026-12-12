package lint

import (
	"fmt"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// The operand rules are worked out in one walk that binds each expression once
// for all of them. Each must still find what it finds alone: a site one rule
// reports is not taken from another, and a rule turned off changes nothing
// for the rest.
func TestOperandRulesShareWalk(t *testing.T) {
	src := `module t #(parameter P = 5) (input logic c, input logic [3:0] a4,
    input logic signed [7:0] s8, input logic [7:0] b8, input logic [15:0] z, output logic o, output logic [15:0] y);
  assign o = (s8 + b8) < a4;
  assign o = ((c ? 8'd1 : 8'd2) + a4) == z;
  assign y = (s8 & a4) - (b8 >= s8) * P;
  assign y = (b8 | z) + a4;
  always_comb begin
    y = z;
    y += s8;
  end
endmodule
`
	rules := []string{"arith-op-mismatch", "bitwise-op-mismatch", "sign-compare", "sign-mixing"}
	pick := func(ds []diag.Diagnostic, code string) []string {
		var out []string
		for _, d := range ds {
			if d.Code == code {
				out = append(out, fmt.Sprintf("%d:%d %s", d.Range.Line, d.Range.Character, d.Message))
			}
		}
		return out
	}
	together := analyze(t, "t.sv", src, only(rules...))
	for _, r := range rules {
		if len(pick(together, r)) == 0 {
			t.Errorf("%s found nothing; the source is meant to give every rule a finding", r)
		}
		alone := analyze(t, "t.sv", src, only(r))
		if a, b := fmt.Sprint(pick(alone, r)), fmt.Sprint(pick(together, r)); a != b {
			t.Errorf("%s alone found %s, with the others %s", r, a, b)
		}
	}
}
