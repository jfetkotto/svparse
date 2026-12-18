package elab

import (
	"strings"
	"testing"
)

// What a type parameter an instance may override decides about a net's data
// type (LRM 6.7.1) or an enum's base type (LRM 6.19 footnote 19) is checked for
// each instance, with the type it is given, and again for a class
// specialization.
func TestTypeParameterDeclarationsPerInstance(t *testing.T) {
	const net = `
module sub #(parameter type T = logic);
  wire T [1:0] w;
  wire T x;
  typedef struct packed { T a; } p_t;
  wire p_t y;
endmodule
`
	const enum = `
module sub #(parameter type T = logic);
  typedef enum T {A, B} e_t;
  e_t e;
endmodule
`
	for _, c := range []struct {
		name, src string
		want      int
		contains  string
	}{
		{"net, default 4-state", net + "module top; sub u (); endmodule", 0, ""},
		{"net, 4-state override", net + "module top; sub #(.T(reg)) u (); endmodule", 0, ""},
		{"net, 2-state override", net + "module top; sub #(.T(bit)) u (); endmodule", 3, "4-state integral"},
		{"net, 2-state default as the top", strings.Replace(net, "T = logic", "T = bit", 1), 3, "4-state integral"},
		{"net, two instances, one wrong", net + "module top; sub u1 (); sub #(.T(int)) u2 (); endmodule", 3, "4-state integral"},
		{"enum, default integral", enum + "module top; sub u (); endmodule", 0, ""},
		{"enum, integral override", enum + "module top; sub #(.T(bit [3:0])) u (); endmodule", 0, ""},
		{"enum, real override", enum + "module top; sub #(.T(real)) u (); endmodule", 1, "must be an integral type"},
		{"enum, real default as the top", strings.Replace(enum, "T = logic", "T = real", 1), 1, "must be an integral type"},
		{"enum, string override", enum + "module top; sub #(.T(string)) u (); endmodule", 1, "must be an integral type"},
		{"enum class, default real", "class C #(type T = real); typedef enum T {A} e_t; e_t e; endclass module top; C c; endmodule", 1, "must be an integral type"},
		{"enum class, real given", "class C #(type T = logic); typedef enum T {A} e_t; e_t e; endclass module top; C #(real) c; endmodule", 1, "must be an integral type"},
		{"enum class, integral given", "class C #(type T = real); typedef enum T {A} e_t; e_t e; endclass module top; C #(int) c; endmodule", 0, ""},
		{"enum, vector base with a dimension", "module top #(parameter type T = logic [1:0]); typedef enum T [3:0] {P = 5, Q} f_t; f_t f; endmodule", 1, "must be an integral type"},
	} {
		_, ds := elaborate(t, c.src, Options{CheckAssignments: true})
		n := 0
		for _, d := range ds {
			if c.contains != "" && strings.Contains(d.Message, c.contains) {
				n++
			}
		}
		if n != c.want || (c.want == 0 && len(ds) != 0) {
			t.Errorf("%s: want %d errors containing %q, got %v", c.name, c.want, c.contains, ds)
		}
	}
}
