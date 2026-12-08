package preprocessor

import "testing"

// The directive carries to the next file of a unit with the macros (LRM
// 3.12.1).
func TestDefaultNettypeCarries(t *testing.T) {
	first := PreprocessDetailed("a.sv", "`default_nettype none\n", nil, Options{})
	second := PreprocessDetailed("b.sv", "module m; endmodule\n", nil, Options{Macros: first.Macros})
	if len(second.Tokens) == 0 || second.Tokens[0].Nettype.String() != "none" {
		t.Errorf("%v", second.Tokens)
	}
	if got := first.Macros.Update(first.Macros, []string{"X"}); got.nettype != first.Macros.nettype {
		t.Error("Update lost the nettype")
	}
}
