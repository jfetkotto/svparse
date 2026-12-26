package elab

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// messages is what src, a design with the top module m, is reported for.
func messages(t *testing.T, src string) []string {
	t.Helper()
	comp := compile(t, map[string]string{"t.sv": src})
	_, ds := Elaborate(t.Context(), comp, Options{Tops: []string{"m"}, CheckAssignments: true})
	m := comp.Model()
	var out []string
	for _, d := range append(append(append(ds, m.Diagnostics()...), m.CheckStatements()...), m.CheckNames()...) {
		if !slices.Contains(out, d.Message) {
			out = append(out, d.Message)
		}
	}
	slices.Sort(out)
	return out
}

// The value of an enum member may be made of the members before it (LRM 6.19),
// wherever the enum is written, whatever its base type is, and whichever of its
// names is asked for first. No value here is one more than the one before it,
// which is what a value that was not worked out used to be, but for that of the
// last member, which has none of its own. Each is proved both ways round: by a
// comparison that has to hold and one that must not, or by a further member that
// repeats it and one that does not.
func TestValuesMadeOfEarlierMembers(t *testing.T) {
	type member struct {
		name  string
		value int
	}
	values := []struct {
		members string // after "A = 5"
		are     []member
	}{
		{"B = A * 2, C", []member{{"B", 10}, {"C", 11}}},
		{"B = A + 3, C", []member{{"B", 8}, {"C", 9}}},
		{"B = 3 + A, C", []member{{"B", 8}, {"C", 9}}},
		{"B = A - 1 + 4, C", []member{{"B", 8}, {"C", 9}}},
		{"B = 2, D = A | B, C", []member{{"D", 7}, {"C", 8}}},
		{"B = $clog2(A), C", []member{{"B", 3}, {"C", 4}}},
		{"B = 2'(A), C", []member{{"B", 1}, {"C", 2}}},
		{"B = int'(A) * 3, C", []member{{"B", 15}, {"C", 16}}},
		{"B = A * 2, D = B * 2, F = D - A, C", []member{{"B", 10}, {"D", 20}, {"F", 15}, {"C", 16}}},
		{"B = tw(A), C", []member{{"B", 12}, {"C", 13}}},
		{"B = A > 2 ? 9 : 1, C", []member{{"B", 9}, {"C", 10}}},
		{"B[2] = A * 4, C", []member{{"B1", 21}, {"C", 22}}},
	}
	bases := []string{"", "int ", "logic [7:0] ", "bit [W-1:0] ", "integer ", "longint "}
	const f = "localparam int W = 8; function automatic int tw(int x); return x + 7; endfunction\n"
	const typed, seen = "typedef ENUM t; t v; ", "USE PROOF "
	places := []struct {
		src string
		// what the type, a variable of it and the scope of the members are
		// written as, "" if there is no such thing, and "none" for the scope if
		// the members are not seen outside the enum.
		typ, variable, scope string
	}{
		{f + "module m; " + typed + seen + "endmodule", "t", "v", ""},
		{f + "module m; typedef ENUM t [2]; t v; " + seen + "endmodule", "", "v", ""},
		{f + "module m; ENUM v; " + seen + "endmodule", "", "v", ""},
		{f + "module m (input ENUM v); " + seen + "endmodule", "", "v", ""},
		{f + "module m #(type t = ENUM); t v; " + seen + "endmodule", "t", "v", ""},
		{"module s #(int W = 3); function automatic int tw(int x); return x + 7; endfunction " + typed + seen + "endmodule module m; s #(8) u(); endmodule", "t", "v", ""},
		{f + "module m; struct packed { ENUM f; } s; endmodule", "", "", "none"},
		{f + "module m; function int g(ENUM x); return 0; endfunction endmodule", "", "", "none"},
		{f + "module m; function int g(); " + typed + "return 0; endfunction endmodule", "", "", "none"},
		{f + "class K; " + typed + "endclass module m; K k; " + seen + "endmodule", "K::t", "", "K::"},
		{"class K #(int W = 3); static function int tw(int x); return x + 7; endfunction " + typed + "endclass module m; K #(8) k; " + seen + "endmodule", "K#(8)::t", "", "K#(8)::"},
		{"package p; " + f + typed + "endpackage module m; " + seen + "endmodule", "p::t", "p::v", "p::"},
		{"package p; " + f + typed + "endpackage module m; import p::*; " + seen + "endmodule", "t", "v", ""},
		{f + typed + "module m; " + seen + "endmodule", "t", "v", ""},
	}
	cases := 0
	check := func(src string, want ...string) {
		cases++
		if got := messages(t, src); !slices.Equal(got, want) {
			t.Errorf("%s\ngot %q, want %q", src, got, want)
		}
	}
	for _, place := range places {
		for _, base := range bases {
			for _, v := range values {
				last := v.are[len(v.are)-1]
				enum := func(more string) string { return "enum " + base + "{A = 5, " + v.members + more + "}" }
				for _, m := range v.are {
					src := strings.NewReplacer("USE", "", "PROOF", "", "ENUM", enum(fmt.Sprintf(", Z = %d", m.value))).Replace(place.src)
					check(src, fmt.Sprintf("enum member %q has the same value %d as %q", "Z", m.value, m.name))
				}
				check(strings.NewReplacer("USE", "", "PROOF", "", "ENUM", enum(", Z = 100")).Replace(place.src))
				if place.scope == "none" {
					continue
				}
				var proof strings.Builder
				var want []string
				for _, m := range v.are {
					fmt.Fprintf(&proof, `if (%[1]s%[2]s != %[3]d) $error("%[2]s is wrong"); if (%[1]s%[2]s == %[3]d) $error("%[2]s"); `, place.scope, m.name, m.value)
					want = append(want, "$error: "+m.name)
				}
				slices.Sort(want)
				uses := []string{"", // each member in turn
					fmt.Sprintf(`if (%s%s != %d) $error("wrong"); `, place.scope, last.name, last.value)}
				if place.typ != "" {
					uses = append(uses, fmt.Sprintf(`if ($bits(%s) < 8) $error("wrong"); `, place.typ),
						fmt.Sprintf(`localparam %s j = %s%s; if (j != %d) $error("wrong"); `, place.typ, place.scope, last.name, last.value))
				}
				if place.variable != "" {
					uses = append(uses, fmt.Sprintf(`if ($bits(%s) < 8) $error("wrong"); `, place.variable))
				}
				for _, use := range uses {
					check(strings.NewReplacer("USE", use, "PROOF", proof.String(), "ENUM", enum("")).Replace(place.src), want...)
				}
			}
		}
	}
	if cases < 5000 {
		t.Errorf("%d cases", cases)
	}
}

// A value is cast to the base type (LRM 6.19), so it is evaluated in the bits of
// the base type if those are more, and extended by its own sign (LRM 6.24.1). One
// that cannot be worked out is not known, nor are the members after it.
func TestValuesOfEnumMembers(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want []string
	}{
		{"module m; enum longint {A = -1} v; if (A != -1 || A[63:32] != 32'hffffffff) $error(\"wrong\"); endmodule", nil},
		{"module m; enum longint {A = 1 << 40, B} v; if (B != 64'h100_0000_0001) $error(\"wrong\"); endmodule", nil},
		{"module m; enum logic [39:0] {A = ~4'h0} v; if (A != 40'hff_ffff_ffff) $error(\"wrong\"); endmodule", nil},
		{"module m; enum logic [7:0] {A = 4'hf + 4'h1, B = 0} v; if (A != 16) $error(\"wrong\"); endmodule", nil},
		{"module m; enum logic [7:0] {A = 4'hf + 4'h1, B = 16} v; endmodule", []string{`enum member "B" has the same value 16 as "A"`}},
		{"module m; enum logic [3:0] {A = 8'd200 + 8'd57} v; if (A != 1) $error(\"wrong\"); endmodule", nil},

		{"module m; int q; typedef enum {A = q, B, C = 5, D} t; if (A == 0) $error(\"A\"); if (B == 1) $error(\"B\"); if (D == 6) $error(\"D\"); endmodule",
			[]string{"\"q\" is not a constant", "$error: D"}},
		{"module m; typedef enum {A = 4, B = f(), C} t; function automatic int f(); return A + 3; endfunction if (B != 7 || C != 8) $error(\"wrong\"); endmodule", nil},
		{"module m; typedef enum {A = 4, B = f(), C} t; function automatic int f(); t x = A; return x + 3; endfunction if (B != 7 || C != 8) $error(\"wrong\"); endmodule", nil},
		{"module m; typedef enum {A = 4, B = A * 2, C} t; localparam t x = A; if (x.next() != B || x.prev() != C || x.last() != C) $error(\"wrong\"); endmodule", nil},
		{"module m; enum {A = 2, B = A * 2} x, y; if (B != 4) $error(\"wrong\"); endmodule", nil},
	} {
		if got := messages(t, tc.src); !slices.Equal(got, slices.Sorted(slices.Values(tc.want))) {
			t.Errorf("%s\ngot %q, want %q", tc.src, got, tc.want)
		}
	}
}

// Names a macro makes with a double backtick all have the position of its use
// (LRM 22.5.1), so nothing about the order of the members can be told from
// where they are.
func TestEnumsFromAMacro(t *testing.T) {
	const outer = "localparam int X_A = 40; if (1) begin : g "
	for _, tc := range []struct{ src, want string }{
		{"`define E(N) typedef enum {N``_A = 1, N``_B = N``_A * 3 + 1, N``_C} N``_t;\nmodule m; `E(X) `E(Y) X_t v; initial v = X_B; if (X_C != 5 || Y_B != 4) $error(\"wrong\"); endmodule", ""},
		{"`define E(N) typedef enum {N``_A = 2, N``_B = N``_A * 3} N``_t; localparam int N``_P = N``_B; localparam N``_t N``_Q = N``_B;\nmodule m; `E(X) if (X_P != 6 || X_Q != 6) $error(\"wrong\"); endmodule", ""},
		{"`define I(N, M) N``_A = 2, M = N``_A * 3\n`define E(N) typedef enum {`I(N, N``_B), N``_C = N``_B + 5} N``_t;\nmodule m; `E(X) `E(Y) if (X_C != 11 || Y_B != 6) $error(\"wrong\"); endmodule", ""},
		{"`define F(N) enum {N``_A = 2, N``_B = N``_A * 3} v``N;\n`define E(N) `F(N``1) `F(N``2)\nmodule m; `E(X) if (X1_B != 6 || X2_B != 6) $error(\"wrong\"); endmodule", ""},
		{"`define V(N) N``_A * 3\nmodule m; enum {X_A = 2, X_B = `V(X)} v; if (X_B != 6) $error(\"wrong\"); endmodule", ""},
		{"`define E(N) enum {N``_A = N``_A + 1, N``_B} v;\nmodule m; " + outer + "`E(X) if (X_A != 41 || X_B != 42) $error(\"wrong\"); end endmodule", ""},
		{"`define E(N) enum {N``_B = N``_A + 1, N``_A = 3} v;\nmodule m; " + outer + "`E(X) if (X_B != 41) $error(\"wrong\"); end endmodule", ""},
		{"`define E(N) enum {N``_A = N``_A + 1, N``_B} v;\nmodule m; `E(X) endmodule", `"X_A" is used before its declaration`},
		{"`define E(N) enum {N``_B = N``_A + 1, N``_A = 3} v;\nmodule m; `E(X) endmodule", `"X_A" is used before its declaration`},
	} {
		if got := strings.Join(messages(t, tc.src), "; "); got != tc.want {
			t.Errorf("%s\ngot %q, want %q", tc.src, got, tc.want)
		}
	}
}

// An enum in a method or a constraint written out of its class is inside the
// class (LRM 8.24, 18.5.1), so each specialization judges it with its own values
// (LRM 8.25), wherever the class is.
func TestEnumsOutsideTheirClass(t *testing.T) {
	const enum = "enum {A = N, B = 1}"
	bodies := map[string][2]string{
		"function":              {"extern function int f();", "function int C::f(); " + enum + " v; return 0; endfunction"},
		"static function":       {"extern static function int f();", "function int C::f(); typedef " + enum + " t; return 0; endfunction"},
		"task":                  {"extern task f();", "task C::f(); begin " + enum + " v; end endtask"},
		"argument":              {"extern function int f(int x);", "function int C::f(int x); return $bits(" + enum + "); endfunction"},
		"constraint":            {"extern constraint f;", "constraint C::f { x > $bits(" + enum + "); }"},
		"constraint in foreach": {"extern constraint f;", "constraint C::f { foreach (w[i]) x > $bits(" + enum + "); }"},
	}
	for name, body := range bodies {
		for place, src := range map[string]string{
			"unit":    "CLASS module m; C#(VALUE) c; endmodule",
			"package": "package p; CLASS endpackage module m; p::C#(VALUE) c; endmodule",
			"module":  "module m; CLASS C#(VALUE) c; endmodule",
		} {
			for _, v := range []struct{ byDefault, value int }{{1, 2}, {2, 1}, {2, 3}, {1, 1}} {
				class := fmt.Sprintf("class C #(int N = %d); rand int x; int w[4]; %s endclass %s", v.byDefault, body[0], body[1])
				want := ""
				if v.value == 1 {
					want = `enum member "B" has the same value 1 as "A"`
				}
				src := strings.NewReplacer("CLASS", class, "VALUE", fmt.Sprint(v.value)).Replace(src)
				if got := strings.Join(messages(t, src), "; "); got != want {
					t.Errorf("%s in %s:\n%s\ngot %q, want %q", name, place, src, got, want)
				}
			}
		}
	}
}

// Each member of a long enum may be made of the one before it, or of a member
// of another long one. This took the cube of the length.
func TestLongChainOfEnumMembers(t *testing.T) {
	const n = 20000
	var chain, other strings.Builder
	for i := 1; i < n; i++ {
		fmt.Fprintf(&chain, ", A%d = A%d + 2", i, i-1)
		fmt.Fprintf(&other, ", B%d = f(A%d) + 1", i, i)
	}
	src := fmt.Sprintf("module s #(int N = 0); function int f(int x); return x; endfunction typedef enum {A0 = N%s} t; enum {B0 = 0%s} v; localparam t x = A%d; if (x != N + %d || B%d != x + 1) $error(\"wrong\"); endmodule module m; s #(8) u(); endmodule",
		&chain, &other, n-1, 2*(n-1), n-1)
	start := time.Now()
	if got := messages(t, src); len(got) != 0 {
		t.Error(got[0])
	}
	if took := time.Since(start); took > time.Minute {
		t.Errorf("%d members took %v", n, took)
	}
}
