package parser

import "testing"

// Legal IEEE 1800-2017 constructs that are easy to reject by mistake.
func TestLegalConstructsAreAccepted(t *testing.T) {
	for _, src := range []string{
		"module m(a, b); input a; output reg [1:0] b = 0; endmodule",
		"module m (.a(x), {b,c}, d[3:0], .p()); input x, b, c; input [7:0] d; endmodule",
		"module m (input .a(x)); wire x; endmodule",
		"class k; virtual PBus #(35) v; virtual interface ifc #(8).mp w; endclass",
		`module m; import "DPI-C" c_name = function void f(); endmodule`,
		`module m; import "DPI-C" context c_name = task t(); export "DPI-C" c2 = function g; endmodule`,
		"extern module a (input b);\nmodule a(.*); endmodule",
		"extern interface i (input b);\nextern program p;\nextern primitive u (output o, input i);",
		"interface i; extern forkjoin task t(); endinterface",
		"module m; task p.t(input int a); endtask function void ifc.f(); endfunction function ifc.g(); endfunction endmodule",
		"module m; wire o,a,b; my_udp (o,a,b); endmodule",
		"module m; ff #p3 i(q, d); sub #8 u(a); sub (strong0, pull1) #(1,2) v (a); endmodule",
		"module m; $unit::t x; endmodule",
		"class k; typedef interface class c; endclass",
		"module m; covergroup g; x: coverpoint a; cross x, y { function int f(); return 1; endfunction bins b = f(); } endgroup endmodule",
		"module m; tri1 scalared signed [3:0] a; wire vectored unsigned [1:0] b; endmodule",
		"module m; initial x = f (* attr *) (y); endmodule",
		"`begin_keywords \"1800-2005\"\nmodule m; int soft, checker; endmodule\n`end_keywords",
		"`begin_keywords \"1800-2009\"\nmodule m; int soft; endmodule\n`end_keywords",
	} {
		if _, n := parseSource("l.sv", src); n != 0 {
			t.Errorf("%d errors: %s", n, src)
		}
	}
}
