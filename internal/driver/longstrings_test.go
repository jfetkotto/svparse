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
	noIntegral  = "text of more than 131072 characters is used as an integral value, wider than the 1048576 bits svparse computes with ()"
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
			for _, n := range []int{3, longText - 1, longText, longText + 1, mostText - 1, mostText, mostText + 1} {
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

// What makes strings without end stops soon, with one message, and holds little
// memory on the way.
func TestStringsThatGrowAreBounded(t *testing.T) {
	const (
		steps = "constant evaluation exceeded 10000000 steps ()"
		held  = "constant evaluation holds more than 64 MiB of strings ()"
		total = "the parameters of this design hold more than 256 MiB of strings ()"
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
		{"recursion", `module m; function automatic string g(string s, int n); string t; t = {s, "x"}; if (n == 0) return t; return g(t, n - 1); endfunction function automatic int f(); ` + mib + ` s = g(s, 200); return 1; endfunction localparam int L = f(); endmodule`, held},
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
