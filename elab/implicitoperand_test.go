package elab

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// An undeclared operand of a port connection is an implicit net, as a bare name
// is; one that is selected from, called or looked into is not (LRM 6.10).
func TestImplicitNetOperands(t *testing.T) {
	const prelude = `
module sub(input logic i); endmodule
module top(input logic a, input logic c);
  function logic f(logic x); return x; endfunction
`
	for conn, declares := range map[string]bool{
		"n | a": true, "~n": true, "c ? n : a": true, "{a, n}": true, "(a & n)": true,
		"n[0]": false, "n.x": false, "f(n)": false,
	} {
		src := prelude + "sub u (.i(" + conn + ")); sub v (.i(" + conn + ")); endmodule"
		d, ds := elaborate(t, src, Options{Tops: []string{"top"}})
		if declares {
			if len(ds) != 0 && ds[0].Code != diag.CodePortWidthMismatch {
				t.Errorf("%s: %v", conn, ds)
			}
			if got := d.Find("top").ImplicitNets; len(got) != 1 || got[0].Name != "n" {
				t.Errorf("%s: implicit nets %v", conn, got)
			}
		} else if len(ds) == 0 {
			t.Errorf("%s: accepted", conn)
		}
		_, ds = elaborate(t, src, Options{Tops: []string{"top"}, DefaultNettype: "none"})
		if len(ds) == 0 {
			t.Errorf("%s: accepted with default_nettype none", conn)
		}
	}
}
