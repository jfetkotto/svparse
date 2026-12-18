package elab

import (
	"strings"
	"testing"
)

// A localparam in a parameter port list needs its data type (LRM 6.20.1
// footnote 22), including one continued from a type parameter or reached after
// a value parameter, and it is reported once however often the module is
// instantiated.
func TestLocalTypeParameterNeedsDefault(t *testing.T) {
	for _, hdr := range []string{
		"localparam type T",
		"localparam type T = int, U",
		"localparam int A = 1, type T",
	} {
		name := hdr[strings.LastIndex(hdr, " ")+1:]
		_, ds := elaborate(t, "module m #("+hdr+") (); endmodule\nmodule top; m a (); m b (); endmodule", Options{Tops: []string{"top"}})
		n := 0
		for _, d := range ds {
			if d.Clause == "6.20.1" && strings.Contains(d.Message, `"`+name+`"`) {
				n++
			}
		}
		if n != 1 {
			t.Errorf("#(%s): want 1 diagnostic for %s, got %v", hdr, name, ds)
		}
	}
	// With a default there is nothing to report.
	mustElab(t, "module m #(localparam type T = int, U = byte) (); endmodule\nmodule top; m a (); endmodule", Options{Tops: []string{"top"}})
}
