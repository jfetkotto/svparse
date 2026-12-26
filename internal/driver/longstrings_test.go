package driver

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/lint"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
	"github.com/jfetkotto/svparse/v2/svint"
)

const (
	// longText is the longest text with an integral value, and mostText the
	// longest constant string (sema's maxIntText and maxConstText).
	longText = svint.MaxWidth / 8
	mostText = 1 << 21

	tooLongText = "a constant string of more than 2097152 characters is longer than svparse evaluates ()"
	noIntegral  = "an integral value is needed here that is wider than the 1048576 bits svparse computes with ()"
)

// textOf is n characters: "zaa...ab".
func textOf(n int) string { return "z" + strings.Repeat("a", n-2) + "b" }

// A constant string has any length (LRM 6.16) up to the limit of this tool,
// whichever way it is made and read, and one over it is one error.
func TestLongConstantStrings(t *testing.T) {
	const functions = `
  function automatic string grow(int n);
    string s = "a";
    while (2 * s.len() <= n) s = {s, s};
    if (s.len() < n) s = {s, s.substr(0, n - s.len() - 1)};
    return s;
  endfunction
  function automatic string put(string s);
    s.putc(0, "z"); s.putc(s.len() - 1, "b"); return s;
  endfunction
  function automatic string twice(string s); string t[2]; t[1] = s; return t[1]; endfunction
  localparam string ONE = "a", Z = "z", B = "b";
`
	makers := []struct{ name, expr string }{
		{"literal", `"LIT"`},
		{"concatenation of literals", `{"LIT", ""}`},
		{"cast", `string'("LIT")`},
		{"replication of a literal", `{"z", {N-2{"a"}}, "b"}`},
		{"replication of a string", `{Z, {N-2{ONE}}, 8'h62}`},
		{"nested replication", `{Z, {(N-2)/2{{2{ONE}}}}, {(N-2)%2{ONE}}, "b"}`},
		{"zero multiplier", `{{0{ONE}}, Z, {N-2{"a"}}, {0{"q"}}, B}`},
		{"function", `{"z", grow(N-2), "b"}`},
		{"putc", `put(grow(N))`},
		{"variable of an array", `twice({"z", grow(N-2), "b"})`},
		{"$sformatf", `$sformatf("z%s%s", {N-2{ONE}}, "b")`},
		{"tolower", `put({N{"A"}}).tolower()`},
		{"toupper", `put({N{"A"}}).toupper().tolower()`},
		{"condition", `N > 1 ? {"LIT"} : "x"`},
	}
	readers := `
  if (S.len() != N) $error("len");
  if (S.getc(0) != "z" || S.getc(1) != "a" || S.getc(N-1) != "b" || S.getc(N) != 0) $error("getc");
  if (S != LIKE || !(S == LIKE) || S < LIKE || S.compare(LIKE) != 0 || S.icompare(LIKE) != 0) $error("compare");
  if (S == {LIKE.substr(0, N-2), "c"} || S >= {LIKE.substr(0, N-2), "c"}) $error("compare with another");
  if (S == "z" || S <= "z" || !S.len()) $error("compare with a literal");
  if (S.substr(N-2, N-1) != "ab" || S.atoi() != 0) $error("substr");
`
	src := func(expr string, n int) string {
		return strings.ReplaceAll(fmt.Sprintf(`
class C #(string S = ""); localparam int L = S.len(); localparam string E = S.substr(S.len()-2, S.len()-1); endclass
module sub #(string S = "", int N = 0, parameter U = 0);
  localparam string LIKE = {"z", {N-2{"a"}}, "b"};
%s
endmodule
module top;
%s
  localparam int N = %d;
  localparam string S = %s;
  typedef struct { int i; string s; } st;
  localparam st M = '{1, S};
  localparam string A [2] = '{"x", S};
  sub #(S, N) u ();
  sub #(M.s, N) v ();
  sub #(.S(A[1]), .N(N)) w ();
  if (C#(S)::L != N || C#(S)::E != "ab") $error("class");
  if (M != '{1, A[1]}) $error("struct");
  if (N %% 2 == 0) begin : g initial $display("%%s", S); end
endmodule`, readers, functions, n, expr), "LIT", textOf(n))
	}
	for _, mk := range makers {
		t.Run(mk.name, func(t *testing.T) {
			for _, n := range []int{3, 4096, 4097, longText - 1, longText, longText + 1, mostText - 1, mostText, mostText + 1} {
				var want []string
				if n > mostText {
					want = []string{tooLongText}
				}
				if strings.HasPrefix(mk.expr, `{"LIT", ""}`) && n == mostText {
					continue // as an integral value it is one "\0" longer (LRM 11.10.3)
				}
				if raceDetector && n > longText+1 && n != mostText+1 {
					continue
				}
				if got := specMessages(t, false, src(mk.expr, n)); !slices.Equal(got, want) {
					t.Errorf("%d characters: got %.300q, want %q", n, got, want)
				}
			}
		})
	}
}

// Text becomes an integral value only where one is asked for: cut to the width
// of its target there (LRM 5.9), and refused where all of it is needed and no
// value is wide enough.
func TestLongTextAsAnInteger(t *testing.T) {
	for _, n := range []int{longText - 1, longText, longText + 1, mostText} {
		var refused []string
		if n > longText {
			refused = []string{noIntegral}
		}
		for _, tc := range []struct {
			name, body string
			want       []string
		}{
			{"to a vector", `localparam bit [15:0] V = "LIT"; localparam logic [11:0] W = {"LIT"}; if (V != 16'h6162 || W != 12'h162) $error("wrong");`, nil},
			{"argument", `function automatic int f(int v); return v; endfunction if (f("LIT") != 32'h61616162) $error("wrong");`, nil},
			{"to a real", `localparam real R = "LIT"; if (!(R > 1e300)) $error("wrong");`, nil},
			{"size cast", `if (8'("LIT") != 8'h62) $error("wrong");`, nil},
			{"untyped parameter", `localparam P = "LIT"; localparam byte B = P; if (B != 8'h62 || $bits(P) != 8*N) $error("wrong");`, nil},
			{"vector replication", `localparam int V = {N/4{32'h12345678}}; if (V != 32'h12345678) $error("wrong");`, nil},
			{"operator", `localparam int V = "LIT" + 1; if (V != 32'h61616163) $error("wrong");`, refused},
			{"comparison", `localparam P = "LIT"; if (P == "a") $error("wrong");`, refused},
			{"select", `localparam P = "LIT"; if (P[7:0] != 8'h62) $error("wrong");`, refused},
			{"condition", `localparam P = (N > 1 ? "LIT" : "x") | 1; if (P == 0) $error("wrong");`, refused},
			{"%h", `localparam string S = "LIT"; localparam string H = $sformatf("%h", S); if (H.len() != 2*N) $error("wrong");`, refused},
			{"bytes", `typedef byte q_t [$]; localparam string S = "LIT"; function automatic int f(string s); q_t q; q = q_t'(s); return q.size(); endfunction if (f(S) != N) $error("wrong");`, refused},
			{"case", `function automatic int f(); case ("LIT") "x": return 1; default: return 2; endcase endfunction if (f() != 2) $error("wrong");`, refused},
		} {
			src := fmt.Sprintf("module top; localparam int N = %d; %s endmodule", n, strings.ReplaceAll(tc.body, "LIT", textOf(n)))
			if got := specMessages(t, false, src); !slices.Equal(got, tc.want) {
				t.Errorf("%s, %d characters: got %.300q, want %q", tc.name, n, got, tc.want)
			}
		}
	}
}

// Replicated strings are strings whatever their count (LRM 11.4.12.2, 6.16),
// which in a constant function changes from one call to the next.
func TestStringReplication(t *testing.T) {
	const cast = "assigning string to bit [15:0] needs a cast (6.22.4)"
	for _, tc := range []struct {
		src  string
		want []string
	}{
		{`module m; string b = {5{"Hi"}}; string a; int i = 2; initial begin a = {i{"Hi"}}; a = {i{b}}; end endmodule`, nil},
		{`module m; int i = 2; string b; bit [15:0] r; initial r = {i{"Hi"}}; endmodule`, []string{cast}},
		{`module m; int i = 2; string b; bit [15:0] r; initial r = {i{b}}; endmodule`, []string{cast}},
		{`module m; parameter N = 1; bit [15:0] r; initial r = {N{"Hi"}}; endmodule`, nil},
		{`module m; function automatic string f(int n); return {n{"ab"}}; endfunction localparam string A = f(2), B = f(3), C = f(0); if (A != "abab" || B != "ababab" || C != "") $error("wrong"); endmodule`, nil},
		{`module m; function automatic string f(string s, int n); for (int i = 0; i < n; i++) s = {s, {i{"x"}}, {i{s}}, "|"}; return s; endfunction if (f("a", 3) != "a|xa||xxa|xa||a|xa|||") $error("wrong"); endmodule`, nil},
		{`module m; parameter N = 0; localparam string S = "q"; localparam string A = {{N{S}}, "x"}, B = {"x", {N{"y"}}}; if (A != "x" || B != "x") $error("wrong"); endmodule`, nil},
		{`module m; localparam string S = "abab"; if (S != {2{"ab"}} || {2{"ab"}} != S) $error("wrong"); endmodule`, nil},
		{`module m; localparam string S = "\303\251A"; if (S.tolower().len() != 3 || S.tolower().getc(2) != "a") $error("wrong"); endmodule`, nil},
	} {
		if got := specMessages(t, false, tc.src); !slices.Equal(got, tc.want) {
			t.Errorf("%s\ngot  %q\nwant %q", tc.src, got, tc.want)
		}
	}
}

// The limits on strings held together leave room for many of a usual length: a
// quarter of each here.
func TestManyStringsWithinTheLimits(t *testing.T) {
	for _, src := range []string{
		`module m; localparam string S = {10000{"abcdef"}}; for (genvar i = 0; i < 2000; i++) begin : g localparam string T = {S, "x"}; end endmodule`,
		`module m; function automatic int f(); string a[]; string s; a = new[1000]; s = {10000{"abcdef"}}; foreach (a[i]) a[i] = {s, "x"}; return a[999].len(); endfunction if (f() != 60001) $error("v"); endmodule`,
	} {
		if got := specMessages(t, false, src); len(got) != 0 {
			t.Errorf("%s: %q", src, got)
		}
	}
}

// An operand wider than any value is no reason to report the rest of the
// expression: what does not need its bits has the value it has beside a small
// one, and what does is one limit of svparse, citing no rule.
func TestBesideAnOverWideOperand(t *testing.T) {
	const wide = "{200000{8'h41}}"
	exprs := []string{
		"0 ? W : '1", "0 ? W : '0", "0 ? W : 'x", "0 ? W : 8'hzz", "1 ? '1 : W", "0 ? W : 5", "0 ? W : -1", "0 ? W : 4'sb1000", "0 ? W : 1.5", "0 ? W : P", "0 ? W : -P",
		"0 ? W : 8'h3 + 8'h4", "0 ? W : ~32'h3", "0 ? W : 8'hf3 << 2", "0 ? W : 9 * P", "0 ? W : 2 - P", "0 ? W : {8'h1, 8'h2}", "0 ? W : {2{8'h7}}", `0 ? W : "ab"`, "0 ? W : P[2:0]", "0 ? W : f(3)", "0 ? W : B",
		"0 ? W : 8'(5)", "0 ? W : $signed(8'hf0)", "0 ? W : $clog2(9)", "(0 ? W : 5) + 1", "(0 ? W : 5) - 6", "(0 ? W : 5) + 8'shff", "(0 ? W : 5) * N", "0 ? W : -N", "0 ? W : ~N", "0 ? W : N >> 1", "0 ? W : N >>> 1", "0 ? W : N / 2", "0 ? W : N % 7", "(0 ? W : 5) < N", "(0 ? W : 251) == N", "0 ? signed'(W) : N", "0 ? signed'(W) : N / 2", "0 ? signed'(W) : N * N", "0 ? signed'(W) : -N", "(0 ? W : 5) == 5", "(0 ? W : 5) > P", "!(0 ? W : 0)", "-(0 ? W : 5)", "&(0 ? W : 5)", "&(0 ? W : '1)", "^(0 ? W : 7)", "~^(0 ? W : 7)",
		"(0 ? W : 5) inside {[4:6]}", "(0 ? W : 5) >> 1", "(0 ? W : 5) && 1", "(0 ? W : 0) ? 3 : 4", "$signed(0 ? W : 5)", "$countones(0 ? W : 5)", "$isunknown(0 ? W : 5)", "f(0 ? W : -1)", "{(0 ? W : 5), 8'h2}",
		"8'(0 ? W : 5)", "$rtoi(1.0 * (0 ? W : 5))", "$bits(W) > 8",
	}
	// Their value needs every bit of W, or of a value as wide.
	needed := []string{"W + 1", "&W", "W == 5", "W && 1", "$countones(W)", "$unsigned(W)", "W[7:0]", "1'bx ? W : 5", "W inside {1}", "W ? 1 : 2", "^(0 ? W : '1)"}
	const decls = "module sub #(parameter Q = 1) (); endmodule module m; localparam int P = 5; localparam logic signed [7:0] N = -5; typedef enum { A, B } e_t; function automatic int f(int a); return a; endfunction "
	uses := []string{
		`localparam int V = E; localparam int R = S; if (V !== R) $error("v");`,
		`localparam logic [7:0] V = E, R = S; if (V !== R) $error("v");`,
		`localparam V = E; localparam logic [11:0] T = V, R = S; if (T !== R) $error("v");`,
		"if (E) begin : g end", "case (E) 1: begin end default: begin end endcase",
		`sub #(E) u ();`, `localparam int V [2] = '{E, 1}; localparam int R = S; if (V[0] !== R) $error("v");`,
		`function automatic byte g(); byte q[4]; q[1] = E; return q[1]; endfunction localparam byte V = g(), R = S; if (V !== R) $error("v");`,
	}
	check := func(e, use string, want []string) {
		src := strings.ReplaceAll(use, "E", "("+strings.ReplaceAll(e, "W", wide)+")")
		src = decls + strings.ReplaceAll(src, "S;", "("+strings.ReplaceAll(e, "W", "32'h41414141")+");") + " endmodule"
		if got := specMessages(t, false, src); !slices.Equal(got, want) {
			t.Errorf("%s in %s:\ngot  %q\nwant %q", e, use, got, want)
		}
	}
	for _, use := range uses {
		for _, e := range exprs {
			check(e, use, nil)
		}
		for _, e := range needed {
			check(e, use, []string{noIntegral})
		}
	}
	for _, src := range []string{
		"typedef enum { X = 0 ? W : 5, Y } e; e v; if (Y != 6) $error(\"v\");",
		`if ({200000{8'h00}}) $error("v"); if (W) begin end else $error("v");`,
		"localparam type T = type(W); localparam T Z = '0; localparam T Y = 5; T v; T q[2]; initial begin v = '1; q[0] = v; end",
		"function automatic type(W) h(); return 1; endfunction logic [7:0] v; initial v = h();",
		"logic [7:0] v, w; logic c; assign w = c ? W : '1; sub #(.Q(0 ? W : '1)) u (); initial case (v) W: v = 1; default: v = W; endcase",
	} {
		if got := specMessages(t, false, decls+strings.ReplaceAll(src, "W", wide)+" endmodule"); len(got) != 0 {
			t.Errorf("%s: %q", src, got)
		}
	}
	// An enum's value is cast to the base type (LRM 6.19), where all ones are
	// -1 in any width.
	for e, want := range map[string][]string{
		"X = 0 ? W : '1, Y = 7 } e; e v; if (X != -1) $error(\"v\"); typedef enum { Z": nil,
		"X = W":          {`the value of enum member "X" does not fit the base type, which holds -2147483648 to 2147483647 (6.19)`},
		"X = 0 ? W : 'x": {`enum member "X" has an x or z value but the base type is 2-state (6.19)`},
	} {
		if got := specMessages(t, false, decls+"typedef enum { "+strings.ReplaceAll(e, "W", wide)+" } e2; e2 v2; endmodule"); !slices.Equal(got, want) {
			t.Errorf("enum %s: %q", e, got)
		}
	}
}

// Which replication counts vary, so that the literals they repeat are a string
// and no vector (LRM Table 6-9): what is no constant expression (LRM 11.2.1).
func TestVaryingReplicationCount(t *testing.T) {
	const decls = `package pk; int i; parameter PP = 2; endpackage interface ii; parameter W = 2; int v; endinterface class K; static int sn; endclass class C #(int p = 1); localparam L = p; endclass
module sub (ii ip, input int pt); typedef struct { int f; } s_t; typedef enum { E0, E1 } e_t; s_t st; e_t e; e_t ea [2]; parameter s_t SP = '{2}; parameter P = 1; localparam string S = "ab"; localparam int AR [2] = '{1, 2}; string ts; int arr [2]; logic [1:0] nt; function automatic int f(int a); return a; endfunction ii u (); bit [15:0] r; const int c = 2;
for (genvar g = 1; g < 3; g++) begin initial r = {(COUNT){"Hi"}}; end endmodule module top; ii q (); sub s (q, 1); endmodule`
	for _, n := range []string{"2", "g", "P", "f(1)", "f(P)", "$bits(pt)", "$bits(r)/8", "$size(arr)", "$clog2(4)", "E1", "u.W", "ip.W", "pk::PP", "C#(3)::L", "S.len()", "SP.f", "AR[1]", "int'(P)", "P ? 1 : 2", "$bits(type(pt))", "e.num()", "e.last()", "e.num() - 1", "ea[0].num()", "arr.size()"} {
		if got := specMessages(t, false, strings.Replace(decls, "COUNT", n, 1)); len(got) != 0 {
			t.Errorf("%s: %q", n, got)
		}
	}
	want := []string{"assigning string to bit [15:0] needs a cast (6.22.4)"}
	for _, n := range []string{"pk::i", "K::sn", "pt", "c", "$urandom", "$time", "f(pt)", "$clog2(pt)", "ts.len()", "e.next()", "st.f", "arr[0]", "AR[pt]", "int'(pt)", "ip.v", "u.v", "pt + 1", "P ? pt : 1"} {
		if got := specMessages(t, false, strings.Replace(decls, "COUNT", n, 1)); !slices.Equal(got, want) {
			t.Errorf("%s: %q", n, got)
		}
	}
}

// A replication of strings with a count of zero is the empty string, also alone
// (LRM Table 6-9), unlike one of bits (LRM 11.4.12.1).
func TestZeroStringReplication(t *testing.T) {
	const (
		alone  = "a replication of zero is only allowed inside a larger concatenation (11.4.12.1)"
		bits   = "replication count must be a positive constant (11.4.12.1)"
		count  = "replication count must be a constant that is not negative (11.4.12.1)"
		minus  = "a replication count is not negative (11.4.12.1)"
		xz     = "a replication count cannot be x or z (11.4.12.1)"
		noInt  = "expected a constant integer (11.2.1)"
		needed = "assigning string to bit [7:0] needs a cast (6.22.4)"
	)
	for _, tc := range []struct {
		src  string
		want []string
	}{
		{`localparam string A = {0{S}}, B = {N{S, "c"}}, C = {0{"ab"}}, D = {N{"ab"}}, E = {0{{"a", "b"}}}; if (A != "" || B.len() != 0 || C != "" || D != "" || E != "") $error("v");`, nil},
		{`localparam P = {0{S}}, Q = {0{"ab"}}; if (P != "" || Q.len() != 0) $error("v");`, nil},
		{`if ({0{S}} != "" || {0{"ab"}} != "" || S == {0{S}}) $error("v");`, nil},
		{`localparam string A = {2{{0{S}}}}, B = {2{{0{"ab"}}}}, C = {{0{"ab"}}, {0{S}}}, D = {{0{"ab"}}}, E = {{0{"a"}}, S, {0{S}}}; if (A != "" || B != "" || C != "" || D != "" || E != S) $error("v");`, nil},
		{`localparam string A = N ? "x" : {0{"ab"}}, B [2] = '{{0{"ab"}}, {0{S}}}, C = string'({0{"ab"}}), D = $sformatf("<%s%s>", {0{S}}, {0{"ab"}}); if (A != "" || B[0] != "" || B[1] != "" || C != "" || D != "<>") $error("v");`, nil},
		{`initial begin t = {0{t}}; t = {0{"ab"}}; t = {N{"ab"}}; t = n ? {0{"ab"}} : "x"; $display("%s", {0{"ab"}}); if ({0{t}} == "") n = 1; end`, nil},
		{`function automatic int f(string s); return s.len(); endfunction initial n = f({0{t}}) + f({0{"ab"}}); if (f({0{S}}) + f({0{"ab"}}) != 0) $error("v");`, nil},
		{`sub #({0{S}}) a (); sub #(.s({0{"ab"}})) b (); if (C#({0{S}})::L + C#({N{"ab"}})::L != 0) $error("v");`, nil},
		{`function automatic string f(int k); return {k{"ab"}}; endfunction function automatic string g(int k); string s = "q"; s = {k{s, "r"}}; return s; endfunction if (f(0) != "" || g(0) != "" || f(2) != "abab" || g(1) != "qr") $error("v");`, nil},
		// Beside bits it is ignored, and the whole is still a vector.
		{`localparam V = {8'h41, {0{"ab"}}}; initial w = {w, {0{"ab"}}}; if (V != 8'h41 || $bits(V) != 8) $error("v");`, nil},
		{`localparam string A = {S, 8'h43}; if (A != "abC") $error("v");`, nil},
		{`initial w = {0{"ab"}};`, []string{needed}},
		{`initial w = {0{t}};`, []string{needed}},
		{`initial w = {0{8'h1}};`, []string{alone}},
		{`initial t = {0{8'h1}};`, []string{alone}},
		{`localparam string A = {0{8'h1}};`, []string{alone, bits}},
		{`localparam string A = {0{t}};`, []string{`"t" is not a constant (11.2.1)`}},
		{`initial t = {-1{t}};`, []string{minus}},
		{`localparam string A = {-1{"ab"}};`, []string{minus, count}},
		{`localparam int M = -1; localparam string A = {M{S}};`, []string{count}},
		{`function automatic string f(int k); return {k{"ab"}}; endfunction localparam string A = f(-1);`, []string{count}},
		{`initial t = {1'bx{t}};`, []string{xz}},
		{`localparam string A = {1'bz{"ab"}};`, []string{xz, noInt, count}},
	} {
		src := `class C #(string s = "x"); localparam int L = s.len(); endclass module sub #(string s); if (s != "") $error("s"); endmodule module m; localparam string S = "ab"; localparam int N = 0; string t; int n; bit [7:0] w; ` + tc.src + ` endmodule`
		if got := specMessages(t, false, src); !slices.Equal(got, tc.want) {
			t.Errorf("%s\ngot  %q\nwant %q", tc.src, got, tc.want)
		}
	}
}

// What makes strings without end stops soon, with one message, and holds little
// memory on the way.
func TestStringsThatGrowAreBounded(t *testing.T) {
	const (
		steps = "constant evaluation exceeded 10000000 steps ()"
		held  = "constant evaluation holds strings of more than 256 Mi characters together ()"
		total = "the string parameters of this design have more than 512 Mi characters together ()"
	)
	mib := `string s = "a"; for (int i = 0; i < 20; i++) s = {s, s};`
	fn := func(body string) string {
		return `class N; string s; N n; endclass module m; function automatic string id(string s, int i); return s; endfunction function automatic int f(); ` + mib + body + ` return 1; endfunction localparam int L = f(); endmodule`
	}
	most := `localparam string A0 = "abcdefgh";`
	for i := range 5 {
		most += fmt.Sprintf(`localparam string A%d = {8{A%d}};`, i+1, i)
	}
	most += `localparam string S = {7{A5}};`
	chain := `localparam string C0 = "abcdefgh";`
	for i := range 60 {
		chain += fmt.Sprintf("localparam string C%d = {%s};\n", i+1, strings.TrimSuffix(strings.Repeat(fmt.Sprintf("C%d, ", i), 8), ", "))
	}
	for _, tc := range []struct {
		name, src string
		want      string
	}{
		{"doubled in a loop", fn(`forever s = {s, s};`), tooLongText},
		{"huge multiplier", `module m; localparam string R = {2000000000{"abcdefgh"}}; localparam int L = R.len(); endmodule`, tooLongText},
		{"huge multiplier in a function", fn(`s = {2000000000{"abcdefgh"}};`), tooLongText},
		{"huge multiplier of a string", fn(`s = {9000000000000000000{s}};`), tooLongText},
		{"$sformatf", fn(`forever s = $sformatf("%s%s", s, s);`), tooLongText},
		{"chain of parameters", `module m; ` + chain + ` endmodule`, tooLongText},
		{"made again and again", fn(`forever begin string t; t = {s, "x"}; end`), steps},
		{"upper case", fn(`forever s = s.toupper();`), steps},
		{"numbers", fn(`forever if (s.atoreal() > 1.0 || s.atoi() == 1) s = "a";`), steps},
		{"comparisons", fn(`begin string t; t = {s.substr(0, 9), s.substr(10, s.len()-1)}; forever if (s != t) s = t; end`), steps},
		{"elements", fn(`begin string a[]; a = new[1000000]; foreach (a[i]) a[i] = {s, "x"}; end`), held},
		{"queue", fn(`begin string q[$]; forever q.push_back({s, "x"}); end`), held},
		{"keys", fn(`begin int a[string]; for (int i = 0; ; i++) a[$sformatf("%s%0d", s, i)] = i; end`), held},
		{"objects", fn(`begin N h, n; forever begin n = new; n.s = {s, "x"}; n.n = h; h = n; end end`), held},
		{"parts of long strings", fn(`begin string a[]; a = new[1000]; foreach (a[i]) begin string t; t = {s, "x"}; a[i] = t.substr(0, 2); end end`), ""},
		{"remembered calls", fn(`for (int i = 0; ; i++) if (id({s, "x"}, i) == "") s = "";`), steps},
		{"recursion", `module m; function automatic string g(string s, int n); string t; t = {s, "x"}; if (n == 0) return t; return g(t, n - 1); endfunction function automatic int f(); ` + mib + ` s = g({s, s.substr(0, 1040000)}, 195); return 1; endfunction localparam int L = f(); endmodule`, held},
		{"many parameters", `module m; ` + most + `for (genvar i = 0; i < 1000; i++) begin : g localparam string T = {S, "x"}; end endmodule`, total},
		{"many overrides", `module m; ` + most + `for (genvar i = 0; i < 1000; i++) begin : g sub #({S, "x"}) u (); end endmodule module sub #(string s = ""); if (s.len() < 9) $error("wrong"); endmodule`, total},
	} {
		t.Run(tc.name, func(t *testing.T) {
			switch tc.name {
			case "made again and again", "upper case", "remembered calls":
				if raceDetector {
					t.Skip("copies some 20 GiB, and in one goroutine")
				}
			}
			var before, after runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&before)
			start := time.Now()
			var want []string
			if tc.want != "" {
				want = []string{tc.want}
			}
			if got := specMessages(t, false, tc.src); !slices.Equal(got, want) {
				t.Errorf("got %.500q, want %q", got, want)
			}
			if d := time.Since(start); d > time.Minute {
				t.Errorf("took %v", d)
			}
			runtime.ReadMemStats(&after)
			if grown := int64(after.HeapSys) - int64(before.HeapSys); grown > 2<<30 {
				t.Errorf("the heap grew by %d MiB", grown>>20)
			}
		})
	}
}

// The language server and the lint rules read long strings too.
func TestLongStringsQueriedAndLinted(t *testing.T) {
	for _, n := range []int{longText + 1, mostText, mostText + 1} {
		src := strings.ReplaceAll(fmt.Sprintf(`module m; localparam string S = "LIT"; localparam P = "LIT"; localparam string A[2] = '{S, P};
  logic [7:0] v; string s; int i;
  always_comb begin v = "LIT"; v = "LIT" + 1; v = P; s = S; if (v == "LIT") v = {"LIT", v}; if (S == "LIT") i = P < v; case (v) "LIT": v = '0; default: v = {%d{8'h1}}; endcase end
  initial $display("LIT", S, {2{P}}); endmodule`, n), "LIT", textOf(n))
		toks, _ := preprocessor.Preprocess("s.sv", src, nil)
		f, errs := parser.Parse("s.sv", toks)
		if len(errs) != 0 {
			t.Fatal(errs)
		}
		c := sema.NewCompilation(sema.Options{})
		c.AddFile(f)
		m := c.Model()
		query(m, f)
		queryFromEnd(m, f)
		design, _ := elab.Elaborate(context.Background(), c, elab.Options{CheckAssignments: true})
		for _, d := range lint.Run(context.Background(), lint.Input{Comp: c, Design: design}, lint.Config{}) {
			if d.Code == diag.CodeInternalError || len(d.Message) > 1000 {
				t.Errorf("%d characters: %.300s", n, d.Message)
			}
		}
	}
}
