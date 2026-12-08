package elab

import "testing"

// Declarations that lead back to themselves are errors or nothing, never a
// stack overflow, which no caller can recover from.
func TestSelfReferencesEnd(t *testing.T) {
	for _, src := range []string{
		"class Foo extends Foo::Bar; endclass\nmodule m; Foo f; initial f.x = 1; endmodule",
		"package p; endpackage\nclass A extends B::C; endclass\nclass B extends A::D; endclass\nmodule m; A a; initial a.x = 1; endmodule",
		"typedef enum e_t { A } e_t;\nmodule m; e_t v; initial v = A; endmodule",
		"module m; typedef enum f { A } e; typedef enum e { B } f; e v; initial v = A; endmodule",
	} {
		elaborate(t, src, Options{CheckAssignments: true})
	}
}
