package preprocessor

import (
	"strings"
	"testing"
)

func TestDirectiveArgumentChecks(t *testing.T) {
	cases := []struct {
		src  string
		want string // substring of the one expected error; empty = none
	}{
		{"`line 1 \"f\" 0\n", ""},
		{"`line 7 \"f\" 2\n", ""},
		{"`line 1 \"f\" 3\n", "level"},
		{"`line 1 f 2\n", "string"},
		{"`line -12 \"f\" 2\n", "positive"},
		{"`line 0 \"f\" 2\n", "positive"},
		{"`line 1 \"f\"\n", "expected a line number"},
		{"`timescale 1ns/1ps\n", ""},
		{"`timescale 10 ns / 100 ps\n", ""},
		{"`timescale 100us / 1ns\n", ""},
		{"`timescale 9 ns / 1 ps\n", "magnitude"},
		{"`timescale 1 ns / 10 ns\n", "precision"},
		{"`timescale 1ns\n", "unit / precision"},
		{"`unconnected_drive pull0\n`nounconnected_drive\n", ""},
		{"`unconnected_drive\n", "pull0 or pull1"},
		{"`unconnected_drive pull2\n", "pull0 or pull1"},
		{"`nounconnected_drive pull0\n", "no argument"},
		{"`pragma protect begin\n", ""},
		{"`pragma\n", "pragma name"},
		{"`resetall\nmodule m; endmodule\n`resetall\n", ""},
		{"module m;\n`resetall\nendmodule\n", "design element"},
		{"interface class c; endclass\n`resetall\n", ""},
		{"`default_decay_time 10\n`default_decay_time infinite\n`default_decay_time 1.5\n", ""},
		{"`default_decay_time\n", "integer, a real or infinite"},
		{"`default_decay_time abc\n", "integer, a real or infinite"},
		{"`default_nettype wire\n`default_nettype none\n", ""},
		{"`default_nettype nosuch\n", "net type or none"},
		{"`default_nettype\n", "net type or none"},
		{"`ifdef A\n`else\n`else\n`endif\n", "`else after `else"},
		{"`ifdef A\n`else\n`elsif B\n`endif\n", "`elsif after `else"},
		{"`ifdef A\n`elsif B\n`else\n`endif\n", ""},
		{"`end_keywords\n", "no matching"},
		{"`begin_keywords \"1800-2023\"\n`end_keywords\n", ""},
		{"`begin_keywords \"9999-0000\"\n`end_keywords\n", "no keyword set"},
		{"module m;\n`begin_keywords \"1800-2023\"\n`end_keywords\nendmodule\n", "inside a design element"},
		{"`define\nmodule m; endmodule\n", "macro name"},
		{"`default_trireg_strength 0\n`default_trireg_strength 250\n", ""},
		{"`default_trireg_strength 300\n", "0 to 250"},
		{"`default_trireg_strength\n", "0 to 250"},
		{"`define include 1\n", "cannot be redefined"},
		{"`define W 8\n", ""},
	}
	for _, c := range cases {
		_, errs := Preprocess("a.sv", c.src, nil)
		switch {
		case c.want == "" && len(errs) != 0:
			t.Errorf("%q: unexpected %+v", c.src, errs)
		case c.want != "" && (len(errs) != 1 || !strings.Contains(errs[0].Message, c.want)):
			t.Errorf("%q: want one error containing %q, got %+v", c.src, c.want, errs)
		}
	}
}
