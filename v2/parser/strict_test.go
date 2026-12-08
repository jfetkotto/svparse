package parser

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/lexer"
)

// Text the LRM's grammar does not allow, beside the nearest text it does.
func TestRejectsWhatTheGrammarDoes(t *testing.T) {
	for _, c := range []struct {
		src string
		ok  bool
	}{
		{"module m; timeunit 1ns / 1ps; timeprecision 1ps; endmodule", true},
		{"module m; timeunit 1ns 1ps; endmodule", false},
		{"module m; timeunit 1ns / ; endmodule", false},
		{"module m; timeprecision 1ps / 1ps; endmodule", false},
		{"module m(a, b); input a, b; endmodule", true},
		{"module m(a, , .c(d[0])); input a; wire [1:0] d; endmodule", true},
		{"module m(a, b b); input a; output b; endmodule", false},
		{"module m( , ); endmodule", true},
		{"module m(a,); input a; endmodule", true},
		{"module m(input a,); endmodule", false},
		{"module m(a, input b); input a; endmodule", false},
		{"module m(input [3:0] a); endmodule", true},
		{"module m(input [:0] a); endmodule", false},
		{"primitive u(output o, input a, b); table 0 0 : 0; endtable endprimitive", true},
		{"primitive u(q, c, d); output q; reg q; input c, d; table (01) 0 : ? : 0; r 1 : b : -; endtable endprimitive", true},
		{"primitive u = (output o, input a); table 0 : 0; endtable endprimitive", false},
		{"primitive u(output o, input a);; table 0 : 0; endtable endprimitive", false},
		{"primitive u(output o, input a); endprimitive", false},
		{"primitive u(output o, input a); table z : 0; endtable endprimitive", false},
		{"primitive u(output o, input a); table 0 : ?; endtable endprimitive", false},
		{"primitive u(output o, input a); table 0 : : 0; endtable endprimitive", false},
		{"primitive u(output o, input a); table r : 0; endtable endprimitive", false},
		{"primitive u(output o, input a, b); table r f : 0 : 1; endtable endprimitive", false},
		{"primitive u(output o, input a); table 0 : 0; 1 : 0 : 1; endtable endprimitive", false},
		{"config c; design lib.top; default liblist a b; cell lib.m use x : config; cell m liblist a; instance top.u use .W(8); endconfig", true},
		{"config c; endconfig", false},
		{"config c; design a; default use x; endconfig", false},
		{"config c; design a; cell lib.m liblist x; endconfig", false},
		{"config c; design a; instance top.u l; endconfig", false},
		{"config c; design a , b; endconfig", false},
		{"package p; import q::a; export q::a, q::*; endpackage", true},
		{"package p; export *::*; endpackage", true},
		{"package p; export ::*; endpackage", false},
		{"package p; export q::a, ; endpackage", false},
		{`module m; export "DPI-C" c = function f; endmodule`, true},
		{`module m; export "DPI-C" c c = function f; endmodule`, false},
		{"module m; (* a, b = 1 *) logic x; endmodule", true},
		{"module m; (* =1 *) logic x; endmodule", false},
		{"module m; (* *) logic x; endmodule", false},
		{"primitive u(o, a); output o; input a; table 0 : 0 endtable endprimitive", false},
		{"primitive u(output o zz, input a); table 0 : 0; endtable endprimitive", false},
		{"primitive u(output o, input a)); table 0 : 0; endtable endprimitive", false},
		{"module m; nmos (o, i, c)); endmodule", false},
		{"module m #(parameter type T ; = logic) (); endmodule", false},
		{"module m; initial f(.a(1), .b()); endmodule", true},
		{"module m; initial f(.a); endmodule", false},
		{"module m; wire logic a; wor [1:0] b; endmodule", true},
		{"module m; wire wire x; endmodule", false},
		{"module m; wor wor v; endmodule", false},
		{"module m(input wire wire x); endmodule", false},
		{"module m(a, b); input a; output end b; endmodule", false},
		{"module m; task u; output end o; o = 1; endtask endmodule", false},
		{"typedef enum end { A } t;", false},
		{"class a; rand int x; protected static int y; endclass", true},
		{"class a; rand rand int x; endclass", false},
		{"class a; virtual virtual function int f(); return 1; endfunction endclass", false},
		{"module m; initial j = !(!a) + -i++ - (-1) + ! (* x *) (a); endmodule", true},
		{"module m; initial j = !!a; endmodule", false},
		{"module m; initial j = - -a; endmodule", false},
		{"module m; initial j = !&a; endmodule", false},
		{"module m; initial j = !++i; endmodule", false},
		{"module m; initial j = ! (* x *) !a; endmodule", false},
		{"extern module a (a, , b);", true},
		{"extern module a (input input b);", false},
		{"module m (input input b); endmodule", false},
		{"module m; function void f(input input a); endfunction endmodule", false},
		{"checker c(); endchecker", true},
		{"checker c(event clk, , input bit a); endchecker", false},
		{"module m; property p(a, ); a; endproperty endmodule", false},
	} {
		toks, _ := lexer.Lex(c.src)
		if _, errs := ParseTokens("t.sv", toks); (len(errs) == 0) != c.ok {
			t.Errorf("%q: accepted should be %v, errors %v", c.src, c.ok, errs)
		}
	}
}
