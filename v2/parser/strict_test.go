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
	} {
		toks, _ := lexer.Lex(c.src)
		if _, errs := ParseTokens("t.sv", toks); (len(errs) == 0) != c.ok {
			t.Errorf("%q: accepted should be %v, errors %v", c.src, c.ok, errs)
		}
	}
}
