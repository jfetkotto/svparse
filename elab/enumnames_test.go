package elab

import (
	"fmt"
	"strings"
	"testing"
)

// What a name in the value of an enum member stands for, wherever the enum is
// written. A member is not visible in its own value, so an outer name is meant
// there (LRM 6.19: "other enum named constants", 26.3), and the names that each
// construct around the enum brings are (LRM 7.12, 11.12, 12.6, 16.8, 18.5.7.1,
// 18.17). The value is proved by a further member that repeats it, which works
// where nothing constant can read it.
func TestNamesInTheValueOfAnEnum(t *testing.T) {
	type inner struct {
		name string
		bits int
	}
	places := []struct {
		src  string // with OUT for the declaration of the outer name
		seen []inner
	}{
		{"module m; OUT if (1) begin : g typedef ENUM t; t x; end endmodule", nil},
		{"module m; OUT if (1) begin : g ENUM x; end endmodule", nil},
		{"module m; OUT if (1) begin : g localparam int k = $bits(ENUM); end endmodule", nil},
		{"module m; OUT function automatic int f(ENUM x); return 0; endfunction endmodule", nil},
		{"module m; OUT function automatic int f(byte q); typedef ENUM t; return 0; endfunction endmodule", []inner{{"q", 8}}},
		{"OUT module m (input ENUM x); endmodule", nil},
		{"OUT module m #(type T = ENUM); T x; endmodule", nil},
		{"module m; OUT class c; typedef ENUM t; t x; endclass c o; endmodule", nil},
		{"module m; OUT class c #(type T = ENUM); T x; endclass c#() o; endmodule", nil},
		{"module m; OUT class d #(type T = int); T x; endclass class c extends d#(ENUM); endclass c o; endmodule", nil},
		{"module m; OUT struct packed {ENUM f;} s; endmodule", nil},
		{"module m; byte w[$]; OUT initial w = w.find with (item > $bits(ENUM)); endmodule", []inner{{"item", 8}, {"item.index", 32}}},
		{"module m; byte w[$]; OUT initial w = w.find(j, k) with (j > $bits(ENUM)); endmodule", []inner{{"j", 8}, {"j.k", 32}}},
		{"module m; byte w[$]; shortint z[$]; OUT initial w = w.find with (item > z.sum(k) with (k + $bits(ENUM))); endmodule", []inner{{"item", 8}, {"item.index", 32}, {"k", 16}}},
		{"module m; byte w[$]; shortint z[$]; OUT initial w = w.find(a) with (a > z.sum(b) with (b + w.sum(c) with (c + $bits(ENUM)))); endmodule", []inner{{"a", 8}, {"b", 16}, {"c", 8}}},
		{"module m; byte w[$]; shortint z[$]; OUT initial w = w.find with (item > z.sum(k) with (k + $bits(struct packed {ENUM f;}))); endmodule", []inner{{"item", 8}, {"k", 16}}},
		{"module m; OUT class c; rand byte x; constraint k { x > $bits(ENUM); } endclass c o; endmodule", []inner{{"x", 8}}},
		{"module m; byte i; OUT class c; rand byte x; int w[4]; constraint k { foreach (w[i]) x > $bits(ENUM); } endclass c o; endmodule", []inner{{"i", 32}, {"x", 8}}},
		{"module m; OUT class c; rand int x; byte w[4]; constraint k { foreach (w[i]) x > w.sum(q) with (q + $bits(ENUM)); } endclass c o; endmodule", []inner{{"i", 32}, {"q", 8}}},
		{"module m; byte w[4]; int v; OUT initial foreach (w[i]) v = w.sum(q) with (q + $bits(ENUM)); endmodule", []inner{{"i", 32}, {"q", 8}}},
		{"module m; int v; OUT initial for (byte i = 0; i < 2; i++) v = $bits(ENUM); endmodule", []inner{{"i", 8}}},
		{"module m; typedef union tagged {byte M; void N;} u; u s; int v; shortint w[2]; OUT initial if (s matches tagged M .n) v = w.sum(q) with (q + $bits(ENUM)); endmodule", []inner{{"n", 8}, {"q", 16}}},
		{"module m; shortint w[2]; OUT let f(byte a) = a + w.sum(q) with (q + $bits(ENUM)); int v; initial v = f(3); endmodule", []inner{{"a", 8}, {"q", 16}}},
		{"module m; logic clk; byte b; shortint w[2]; OUT property p(byte a); @(posedge clk) a == w.sum(q) with (q + $bits(ENUM)); endproperty assert property (p(b)); endmodule", []inner{{"a", 8}, {"q", 16}}},
		{"module m; logic clk; byte b; OUT sequence p(byte a); @(posedge clk) a == $bits(ENUM); endsequence assert property (p(b)); endmodule", []inner{{"a", 8}}},
		{"module m; int v; shortint w[2]; OUT initial randsequence (s) s : t(3); t(byte a) : { byte l; v = w.sum(q) with (q + $bits(ENUM)); }; endsequence endmodule", []inner{{"a", 8}, {"l", 8}, {"q", 16}}},
		{"module m; OUT covergroup g with function sample(byte a); coverpoint a + $bits(ENUM); endgroup g o = new; endmodule", []inner{{"a", 8}}},
		{"module m; OUT for (genvar i = 0; i < 1; i++) begin : g typedef ENUM t; end endmodule", []inner{{"i", 32}}},
	}
	const illegal = -1
	type read struct {
		outer, members string
		value          int // of the last member, or illegal
	}
	for _, place := range places {
		reads := []read{
			{"localparam int A = 40;", "A = A + 1", 41},
			{"localparam int A = 40;", "A = A", 40},
			{"localparam int A1 = 40;", "A[2] = A1 + 1", 42},
			{"", "A = A + 1", illegal},
			// Not one more than the value before it, which is what a value
			// that was not worked out used to be.
			{"", "A = 40, B = A * 2", 80},
			{"localparam int A = 40;", "A = 50, B = A * 2", 100},
			{"localparam int A = 40;", "A = 50, B = A * 2, C = B + A", 150},
			{"", "B = A + 1, A = 40", illegal},
			{"localparam int A = 40;", "B = A + 1, A = 60", 41},
		}
		for _, in := range place.seen {
			reads = append(reads, read{"", fmt.Sprintf("A = $bits(%s) + 100", in.name), in.bits + 100},
				read{"", fmt.Sprintf("A = 1, B = $bits(%s) + 100", in.name), in.bits + 100})
			// A member may have the name of one of these where no rule forbids
			// it, and is meant by the values after it. An argument of a function
			// is in one scope with its body (LRM 23.9), and a genvar is a
			// localparam of each block (LRM 27.4).
			if !strings.Contains(in.name, ".") && !strings.Contains(place.src, "f(byte q)") && !strings.Contains(place.src, "genvar i") {
				reads = append(reads, read{"", fmt.Sprintf("%[1]s = 30, B = %[1]s * 3", in.name), 90})
			}
		}
		for _, r := range reads {
			for _, last := range []int{r.value, 77} {
				enum := fmt.Sprintf("enum {%s, ZZ = %d}", r.members, last)
				if last == illegal {
					enum = fmt.Sprintf("enum {%s}", r.members)
				}
				src := strings.NewReplacer("OUT", r.outer, "ENUM", enum).Replace(place.src)
				comp := compile(t, map[string]string{"t.sv": src})
				_, ds := Elaborate(t.Context(), comp, Options{Tops: []string{"m"}, CheckAssignments: true})
				m := comp.Model()
				ds = append(append(append(ds, m.Diagnostics()...), m.CheckStatements()...), m.CheckNames()...)
				want, found, other := "", false, false
				switch {
				case r.value == illegal:
					want = "is used before its declaration"
				case last == r.value:
					want = "has the same value"
				}
				for _, d := range ds {
					is := want != "" && strings.Contains(d.Message, want)
					found = found || is
					other = other || !is && r.value != illegal
				}
				if found != (want != "") || other {
					t.Errorf("%s\ngot %v, want %q", src, ds, want)
				}
			}
		}
	}
}

// The iterator of a call around an enum has its value in a constant function,
// and what a macro supplies is read where the macro is used.
func TestValuesAroundAnEnum(t *testing.T) {
	for _, src := range []string{
		"module m; function automatic int f(); int w[2]; w = '{1, 2}; return w.sum(j) with (j + w.sum(k) with (k * j + $bits(enum {A}))); endfunction if (f() != 140) $error(\"wrong\"); endmodule",
		"module m; function automatic int f(); int w[2]; w = '{1, 2}; return w.sum(j) with (w.sum(k) with (j.index + k.index + $bits(enum {A}))); endfunction if (f() != 132) $error(\"wrong\"); endmodule",
		"module m; function automatic int f(); byte w[2]; int z[2]; w = '{1, 2}; z = '{0, 0}; return w.sum(j) with (z.sum(k) with ($bits(enum logic [$bits(j)-1:0] {A}))); endfunction if (f() != 32) $error(\"wrong\"); endmodule",
		"`define V A + 1\nmodule m; localparam int A = 3; if (1) begin : g typedef enum {A = `V, B} t; if (B != 5) $error(\"wrong\"); end endmodule",
		"`define E enum {A = A + 1, B}\nmodule m; localparam int A = 3; if (1) begin : g localparam int k = $bits(`E); if (B != 5) $error(\"wrong\"); end endmodule",
		"`define T typedef enum {A = A + 1, B} t;\nmodule m; localparam int A = 3; if (1) begin : g `T if (B != 5) $error(\"wrong\"); end endmodule",
		"module m; localparam int A = 3; if (1) begin : g typedef enum {A = $bits(enum {C = A, D}), B = D} t; if (B != 4) $error(\"wrong\"); end endmodule",
		"module m; localparam int A = 3; if (1) begin : g typedef enum logic [A:0] {A = 9, B} t; if ($bits(t) != 4) $error(\"wrong\"); end endmodule",
	} {
		comp := compile(t, map[string]string{"t.sv": src})
		_, ds := Elaborate(t.Context(), comp, Options{Tops: []string{"m"}, CheckAssignments: true})
		if ds = append(ds, comp.Model().CheckNames()...); len(ds) != 0 {
			t.Errorf("%s: %v", src, ds)
		}
	}
}
