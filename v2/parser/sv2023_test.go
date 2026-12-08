package parser

import "testing"

// Syntax added by IEEE 1800-2023.
func TestSyntax2023IsAccepted(t *testing.T) {
	for _, src := range []string{
		"`define A\n`ifdef (A && !B)\nmodule m; endmodule\n`endif",
		"`ifndef ((A || B) -> C <-> D)\n`elsif (A)\n`endif",
		"module m; string s = \"\"\"two\nlines with \"quotes\" \"\"\"; endmodule",
		"module m; typedef union soft { logic [7:0] a; logic [5:0] b; } u_t; union soft packed { bit x; } v; endmodule",
		"module m; initial if (x inside {[10 +/- 2], [50 +%- 3]}) ; endmodule",
		"class :final c; endclass\nvirtual class :final d; endclass",
		"class d extends c; virtual function :extends int f(); return 1; endfunction function :initial :final void g(); endfunction task :final t(); endtask endclass",
		"class c; extern function :extends :final void f(); endclass",
		"class d extends c(default); function new(default, int x); super.new(default); endfunction endclass",
		"module m; task automatic t(ref static int a, const ref static b); endtask endmodule",
	} {
		if _, n := parseSource("n.sv", src); n != 0 {
			t.Errorf("%d errors: %s", n, src)
		}
	}
}

func TestBad2023SyntaxIsReported(t *testing.T) {
	for _, src := range []string{
		"`ifdef (A &&)\n`endif",
		"`ifdef (A B)\n`endif",
		"`ifdef (\n`endif",
		"module m; string s = \"\"\"unterminated; endmodule",
		"class c; function :virtual void f(); endfunction endclass",
		"class :extends c; endclass",
		"module m; function void f(default); endfunction endmodule",
	} {
		if _, n := parseSource("n.sv", src); n == 0 {
			t.Errorf("accepted without a diagnostic: %s", src)
		}
	}
}
