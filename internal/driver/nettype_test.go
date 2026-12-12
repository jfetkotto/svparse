package driver

import (
	"strings"
	"testing"
)

// `default_nettype applies to the modules declared after it, until the next one
// or `resetall (LRM 22.8, 22.3).
func TestDefaultNettypeDirective(t *testing.T) {
	const sub = "module s(input wire i); endmodule\n"
	for name, tc := range map[string]struct {
		src    string
		errors int
	}{
		"bare":     {"`default_nettype none\n" + sub + "module top; s u(.i(k)); endmodule", 1},
		"operand":  {"`default_nettype none\n" + sub + "module top; s u(.i(k | 1'b0)); endmodule", 1},
		"assign":   {"`default_nettype none\nmodule top; assign k = 1'b0; endmodule", 1},
		"restored": {"`default_nettype none\n" + sub + "`default_nettype wire\nmodule top; s u(.i(k)); endmodule", 0},
		"resetall": {"`default_nettype none\n" + sub + "`resetall\nmodule top; s u(.i(k)); endmodule", 0},
		"skipped":  {"`ifdef NOPE\n`default_nettype none\n`endif\n" + sub + "module top; s u(.i(k)); endmodule", 0},
		"before":   {sub + "module top; s u(.i(k)); endmodule\n`default_nettype none\n", 0},
	} {
		got := checkSource(t, tc.src)
		n := 0
		for _, g := range got {
			if strings.HasPrefix(g, "error") && strings.Contains(g, `"k"`) {
				n++
			}
		}
		if (n > 0) != (tc.errors > 0) {
			t.Errorf("%s: %v", name, got)
		}
	}
}
