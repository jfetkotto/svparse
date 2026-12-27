package elab

import (
	"fmt"
	"strings"
	"testing"
)

// Every kind of element, place of an enum, use of the parameter it is in,
// dependence and value (LRM 6.19, 8.25, 23.10), against what the rule says: an
// enum is judged with the values the instance or specialization has, the same in
// a default that is overridden, and once if it rests on no parameter.
func TestEnumsJudgedByOneRule(t *testing.T) {
	type value struct{ width, a int } // of the base, and of A; B is 1
	const valid, tooBig, repeated = 0, 1, 2
	problem := func(v value) int {
		switch {
		case v.a >= 1<<v.width:
			return tooBig
		case v.a == 1:
			return repeated
		}
		return valid
	}
	message := []string{"", "does not fit the base type", "has the same value"}
	values := map[string][]value{
		"base and value": {{3, 2}, {1, 3}, {2, 1}},
		"value":          {{2, 2}, {2, 5}, {2, 1}},
		"nothing":        {{3, 2}, {1, 3}, {2, 1}},
	}
	cases := 0
	for _, elem := range []string{"module", "interface", "class"} {
		for _, place := range []string{"value parameter", "$bits", "type parameter", "type argument", "port", "typedef"} {
			for i := range 2 * 2 {
				overridden, named := i&1 != 0, i&2 != 0
				if elem == "class" && place == "port" || place == "value parameter" && overridden {
					continue // there is no such thing
				}
				for rests, vs := range values {
					for _, decl := range vs {
						for _, inst := range vs {
							base, a := "W-1", "V"
							switch rests {
							case "value":
								base = fmt.Sprint(inst.width - 1)
							case "nothing":
								if decl != inst {
									continue
								}
								base, a = fmt.Sprint(inst.width-1), fmt.Sprint(inst.a)
							}
							enum := fmt.Sprintf("enum logic [%s:0] {A = %s, B = 1}", base, a)
							k := map[string]string{"value parameter": enum + " k = B", "$bits": "int k = $bits(" + enum + ")",
								"type parameter": "type k = " + enum, "type argument": "type k = D#(" + enum + ")"}[place]
							if k == "" {
								k = "type k = int"
							}
							ports, conn, body, over := "", "", "", ""
							switch place {
							case "port":
								ports, conn = "input "+enum+" p", ".p()"
							case "typedef":
								body = "typedef " + enum + " t; t x; "
							}
							if named {
								body += "localparam int y = A; "
							}
							if overridden {
								over = ", .k(byte)"
								if place == "$bits" {
									over = ", .k(7)"
								}
							}
							head := fmt.Sprintf("s #(int W = %d, int V = %d, %s)", decl.width, decl.a, k)
							values := fmt.Sprintf("s #(.W(%d), .V(%d)%s)", inst.width, inst.a, over)
							src := "class D #(type T = int); T x; endclass "
							if elem == "class" {
								src += fmt.Sprintf("class %s; %sendclass module m; %s u, v; endmodule", head, body, values)
							} else {
								src += fmt.Sprintf("%s %s (%s); %send%s module m; %s u(%s), v(%s); endmodule", elem, head, ports, body, elem, values, conn, conn)
							}
							want := problem(inst)
							cases++
							comp := compile(t, map[string]string{"t.sv": src})
							_, ds := Elaborate(t.Context(), comp, Options{Tops: []string{"m"}, CheckAssignments: true})
							ds = append(ds, comp.Model().CheckStatements()...)
							ok := len(ds) == 0
							if want != valid {
								ok = len(ds) == 1 && ds[0].Clause == "6.19" && strings.Contains(ds[0].Message, message[want])
							}
							if !ok {
								t.Errorf("%s, %s, rests on %s, overridden %v, named %v:\n%s\ngot %v, want %q", elem, place, rests, overridden, named, src, ds, message[want])
							}
						}
					}
				}
			}
		}
	}
	if want := (2*22 + 18) * 21; cases != want { // so that no row is lost unseen
		t.Errorf("%d cases, want %d", cases, want)
	}
}

// What the table does not reach.
func TestEnumsJudgedElsewhere(t *testing.T) {
	const tooBig, twice = "does not fit", "same value"
	for _, tc := range []struct{ name, src, want string }{
		{"iteration of a loop", "module m; for (genvar i = 0; i < 2; i++) begin : g typedef enum {A = i, B = 1} t; end endmodule", twice},
		{"block not selected", "module m #(int n = 1); if (n > 3) begin : g typedef enum {A = n, B = 1} t; end endmodule", ""},
		{"function", "module s #(int n = 5); function int f(); typedef enum {A = n, B = 1} t; return A; endfunction endmodule module m; s #(1) u(); endmodule", twice},
		{"checker", "module s #(int n = 5); checker c(logic x); typedef enum {A = n, B = 1} t; endchecker endmodule module m; s #(1) u(); endmodule", twice},
		{"class in a module", "module s #(int n = 5); class C #(int k = 0); typedef enum {A = n, B = k} t; endclass C#(1) c; endmodule module m; s #(1) u(); endmodule", twice},
		{"class in a module, as declared", "module s #(int n = 1); class C #(int k = 1); typedef enum {A = n, B = k} t; endclass C#(1) c; endmodule module m; s #(5) u(); endmodule", ""},
		{"defparam", "module s; parameter int n = 5; typedef enum {A = n, B = 1} t; endmodule module m; s u(); defparam u.n = 1; endmodule", twice},
		{"default of a body parameter", "module s; parameter int n = 5; parameter int k = $bits(enum {A = n, B = 1}); endmodule module m; s #(1) u(); endmodule", twice},
		{"default of a body parameter, overridden", "module s; parameter int n = 5; parameter int k = $bits(enum {A = n, B = 1}); endmodule module m; s #(1, 3) u(); endmodule", twice},
		{"default of a body parameter, overridden, right in the instance", "module s; parameter int n = 1; parameter int k = $bits(enum {A = n, B = 1}); endmodule module m; s #(5, 3) u(); endmodule", ""},
		{"same value given and by default", "module s #(int n = 5, int k = $bits(enum {A = n, B = 1})); endmodule module m; s #(1, 32) u(); s #(1) v(); endmodule", twice},
		{"same value given and by default, in a class", "class C #(int n = 5, int k = $bits(enum {A = n, B = 1})); endclass module m; C#(1, 32) u; C#(1) v; endmodule", twice},
		{"named with no value", "module s #(int n = 5, int k = $bits(enum {A = n, B = 1})); endmodule module m; s #(.n(1), .k()) u(); endmodule", twice},
		{"named with no value, in a class", "class C #(int n = 5, int k = $bits(enum {A = n, B = 1})); endclass module m; C#(.n(1), .k()) u; endmodule", twice},
		{"specialization that is extended", "class C #(int n = 5, int k = $bits(enum {A = n, B = 1})); endclass class E extends C#(1); endclass module m; E u; endmodule", twice},
		{"overridden, of a base class", "class C #(int n = 5, type T = enum {A = n, B = 1}); T x; endclass class E extends C#(1, int); endclass module m; E c; endmodule", twice},
		{"overridden, of a handle", "class C #(int n = 5, type T = enum {A = n, B = 1}); T x; endclass module m; typedef C#(1, int) h; h c; endmodule", twice},
		{"overridden, only named", "class C #(int n = 5, type T = enum {A = n, B = 1}); endclass module m; int i = C#(1, int)::B; endmodule", twice},
		{"overridden, right in the specialization", "class C #(int n = 1, type T = enum {A = n, B = 1}); T x; endclass module m; C#(2, int) c; endmodule", ""},
		{"in a class that an overridden default names", "class D #(int n = 0); typedef enum {A = n, B = 1} e; endclass module s #(int n = 5, type T = D#(n)); endmodule module m; s #(1, int) u(); endmodule", twice},
		{"in a class that an overridden default of a class names", "class D #(int n = 0); typedef enum {A = n, B = 1} e; endclass class C #(int n = 5, type T = D#(n)); endclass module m; C#(1, int) u; endmodule", twice},
		{"program", "program s #(int n = 5); typedef enum {A = n, B = 1} t; endprogram module m; s #(1) u(); endmodule", twice},
		{"value parameter by another", "class C #(int W = 4, enum {A = W, B} k = B); typedef enum logic [W-1:0] {X = 3, Y = 0} t; endclass module m; C#(1) c; endmodule", tooBig},
		{"value parameter by itself", "class C #(int W = 4, enum {A = W, B} k = type(k)'(0)); typedef enum logic [W-1:0] {X = 3, Y = 0} t; endclass module m; C#(1) c; endmodule", tooBig},
	} {
		for _, check := range []bool{false, true} {
			_, ds := elaborate(t, tc.src, Options{Tops: []string{"m"}, CheckAssignments: check})
			if tc.want == "" && len(ds) != 0 || tc.want != "" && (len(ds) != 1 || !strings.Contains(ds[0].Message, tc.want)) {
				t.Errorf("%s, assignments checked %v: got %v, want %q", tc.name, check, ds, tc.want)
			}
		}
	}
}
