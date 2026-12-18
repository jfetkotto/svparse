package elab

import (
	"context"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// A localparam in a parameter port list needs its data type (LRM 6.20.1
// footnote 22), including one continued from a type parameter or reached after
// a value parameter, and it is reported once however often the module is
// instantiated. A parameter in the body of an element with a port list is local
// too (LRM 6.20.1), so the last form is the body one.
func TestLocalTypeParameterNeedsDefault(t *testing.T) {
	for _, hdr := range []string{
		"localparam type T",
		"localparam type T = int, U",
		"localparam int A = 1, type T",
		"int W = 1) (); parameter type T; endmodule\nmodule unused #(int Z = 1", // a body parameter is local (LRM 6.20.1)
	} {
		name := "T"
		if strings.HasPrefix(hdr, "localparam type T = int") {
			name = "U"
		}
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

// A default that was written but is malformed is a syntax error, not a
// parameter with no default, so nothing is added to it.
func TestMalformedLocalDefaultNotMissing(t *testing.T) {
	for _, src := range []string{
		"module m #(localparam type T = ) (); endmodule",
		"module m; localparam type T = ; endmodule",
		"module m #(localparam int A = ) (); endmodule",
		"module m; localparam int A = ; endmodule",
	} {
		c := sema.NewCompilation(sema.Options{})
		toks, _ := preprocessor.Preprocess("t.sv", src+"\nmodule top; m a (); endmodule", nil)
		f, _ := parser.Parse("t.sv", toks)
		c.AddFile(f)
		_, ds := Elaborate(context.Background(), c, Options{Tops: []string{"top"}})
		for _, d := range ds {
			if d.Clause == "6.20.1" {
				t.Errorf("%s: unexpected %v", src, d)
			}
		}
	}
}
