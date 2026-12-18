package parser

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// nestedArgShapes are call arguments nested depth deep, each level an
// argument that the parser first reads as an expression and then, on meeting
// a property operator or an edge keyword, as a property or event expression
// (LRM 16.8.1, A.2.10). The broken ones are what a buffer holds while it is
// being typed.
var nestedArgShapes = []struct {
	name             string
	open, leaf, tail string
	broken           bool
}{
	{name: "plain", open: "f(", leaf: "a", tail: ")"},
	{name: "implication", open: "f(", leaf: "a |-> 1", tail: " |-> 1)"},
	{name: "delay", open: "f(", leaf: "a ##1 b", tail: " ##1 b)"},
	{name: "paren", open: "f((", leaf: "a |-> 1", tail: ") |-> 1)"},
	{name: "named", open: "f(.p(f(", leaf: "a |-> 1", tail: " |-> 1)))"},
	{name: "concat", open: "f({", leaf: "a |-> 1", tail: "} |-> 1)", broken: true},
	{name: "edge", open: "f((", leaf: "a negedge", tail: "))", broken: true},
	{name: "eventor", open: "f((", leaf: "(x iff y) or negedge clk", tail: ") or negedge clk)"},
	{name: "unclosed", open: "f((", leaf: "a |-> 1", broken: true},
}

func nestedArgSource(open, leaf, tail string, depth int) string {
	return "module m;\n  initial x = " + strings.Repeat(open, depth) + leaf + strings.Repeat(tail, depth) +
		";\n  wire w;\nendmodule\n"
}

// BenchmarkNestedCallArgs parses each shape of nestedArgShapes at growing
// depths: the cost of a level must not multiply the cost of the levels inside
// it.
func BenchmarkNestedCallArgs(b *testing.B) {
	for _, s := range nestedArgShapes {
		for _, depth := range []int{4, 8, 12, 16, 20} {
			benchParse(b, fmt.Sprintf("%s/%d", s.name, depth), nestedArgSource(s.open, s.leaf, s.tail, depth), true)
		}
	}
}

// TestNestedCallArgsLinear checks that parsing nested call arguments costs
// about twice as much at twice the depth, counted in allocations, which
// unlike time do not vary from run to run. Reading an argument again used to
// read every argument in it again: 12 levels of "f((" around "a negedge" made
// 5.8 million allocations.
func TestNestedCallArgsLinear(t *testing.T) {
	allocs := func(src string) float64 {
		toks, _ := preprocessor.Preprocess("x.sv", src, nil)
		return testing.AllocsPerRun(2, func() { Parse("x.sv", toks) })
	}
	for _, s := range nestedArgShapes {
		const depth = 6
		a, b := allocs(nestedArgSource(s.open, s.leaf, s.tail, depth)), allocs(nestedArgSource(s.open, s.leaf, s.tail, 2*depth))
		if b > 3*a {
			t.Errorf("%s: %.0f allocations at depth %d, %.0f at depth %d: more than linear", s.name, a, depth, b, 2*depth)
		}
		// Past maxExprDepth what is too deep is skipped, but the levels above
		// it must not cost more for it.
		const deep = 300
		if c := allocs(nestedArgSource(s.open, s.leaf, s.tail, deep)); c > 250*deep {
			t.Errorf("%s: %.0f allocations at depth %d, past the expression depth limit", s.name, c, deep)
		}
	}
}

// TestNestedCallArgsRecover checks that a nested argument list, finished or
// being typed, costs no more than a statement and spoils nothing after it: the
// wire declared after the statement is still in the module.
func TestNestedCallArgsRecover(t *testing.T) {
	for _, s := range nestedArgShapes {
		for _, depth := range []int{1, 7, 40} {
			src := nestedArgSource(s.open, s.leaf, s.tail, depth)
			toks, _ := preprocessor.Preprocess("x.sv", src, nil)
			f, errs := Parse("x.sv", toks)
			if len(errs) == 0 && s.broken {
				t.Errorf("%s/%d: no error", s.name, depth)
			}
			if len(errs) != 0 && !s.broken {
				t.Errorf("%s/%d: %v", s.name, depth, errs[0])
			}
			if !strings.Contains(ast.Dump(f), "(variable w <wire>)") {
				t.Errorf("%s/%d: the wire after the statement is lost:\n%s", s.name, depth, ast.Dump(f))
			}
		}
	}
}

// parseBothWays parses src with the argument memo and without it, and fails
// if the trees, with positions, or the errors differ.
func parseBothWays(t *testing.T, src string) {
	t.Helper()
	toks, _ := preprocessor.Preprocess("x.sv", src, nil)
	f, errs := Parse("x.sv", toks)
	argMemoOff = true
	g, errs2 := Parse("x.sv", toks)
	argMemoOff = false
	for _, e := range errs2 {
		if strings.Contains(e.Message, "levels deep") {
			return // past maxExprDepth the memo keeps the first reading
		}
	}
	if a, b := ast.DumpWithPositions(f), ast.DumpWithPositions(g); a != b {
		t.Fatalf("%q: the memo changes the tree:\n%s\nwithout it:\n%s", src, a, b)
	}
	if !slices.Equal(errs, errs2) {
		t.Fatalf("%q: the memo changes the errors:\n%v\nwithout it:\n%v", src, errs, errs2)
	}
}

// argMemoSeeds are arguments read more than once: properties, sequences and
// event expressions, broken and whole, nested in calls.
var argMemoSeeds = []string{
	"module m; initial x = f(f(a |-> 1) |-> 1, g(b ##1 c) ##1 d); endmodule",
	"module m; initial x = f((f((a negedge)))); endmodule",
	"module m; initial x = f((f(((x iff y) or negedge clk)) or posedge c)); endmodule",
	"module m; initial x = f((f((posedge a or edge b, x iff y)))); endmodule",
	"module m; initial x = f(.p(f(g(a |-> 1) |-> 1))); endmodule",
	"module m; initial x = f({f({a |-> 1} |-> 1)} |-> 1); endmodule",
	"module m; initial x = f((f((a |-> 1",
	"module m; initial x = f(f(a |-> (b, c = 1)) |-> g(@(posedge clk) a ##1 b)); endmodule",
	"module m; assert property (s(t(a ##1 b) ##1 c, @* d) |-> e); endmodule",
	"module m; assert property (@(posedge clk) s(t(@(posedge c) a) and u(not b)) |=> (c ##[1:2] d)); endmodule",
	"module m; initial x = f(g(a ? b : c &&& d) |-> h(e matches 1 ? 1 : 0)); endmodule",
	"module m; initial x = f(g($rose(a, @(posedge clk)) |-> 1) |-> h(1)); endmodule",
	"module m; initial x = f(g(type(int), , default) |-> 1, h(,)); endmodule",
	"module m; initial x = f(g(h(a +) |-> ) |-> ; wire w; endmodule",
	"module m; c u(.p(f(g(a |-> b) |-> c)), .q(s(x) ##1 y)); endmodule",
	"module m; property p; f(g(a |-> 1) |-> 1) |-> s(t(b) ##1 c); endproperty endmodule",
}

func TestArgMemoSameTree(t *testing.T) {
	for _, s := range argMemoSeeds {
		parseBothWays(t, s)
	}
	for _, s := range nestedArgShapes {
		for depth := 1; depth <= 6; depth++ {
			parseBothWays(t, nestedArgSource(s.open, s.leaf, s.tail, depth))
		}
	}
}

// FuzzArgMemoSameTree checks that the argument memo never changes a tree or an
// error. Without the memo the cost is exponential in the nesting, so deeply
// nested inputs are left out.
func FuzzArgMemoSameTree(f *testing.F) {
	for _, s := range argMemoSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		depth, deepest := 0, 0
		for _, r := range src {
			switch r {
			case '(', '{', '[':
				depth++
				deepest = max(deepest, depth)
			case ')', '}', ']':
				depth--
			}
		}
		if deepest > 6 || len(src) > 400 {
			t.Skip()
		}
		parseBothWays(t, src)
	})
}

// TestArgStateCoversParser makes each field of parser say how the argument
// memo treats it: a field that can change how an argument is read is part of
// argState, or the memo key handles it.
func TestArgStateCoversParser(t *testing.T) {
	inState := map[string]bool{}
	for f := range reflect.TypeFor[argState]().Fields() {
		inState[f.Name] = true
	}
	handled := map[string]string{
		"toks":          "never changes within one parser",
		"pos":           "the key, and the end is kept",
		"errs":          "the errors an argument added are kept and added again",
		"soft":          "how many were soft is kept and added again",
		"fallback":      "never changes within one parser",
		"exprDepth":     "changes what is read only past maxExprDepth, where the first reading stands (see argmemo.go)",
		"stmtDepth":     "in the key",
		"genDepth":      "in the key",
		"inProp":        "only whether it is zero is asked, which is in the key",
		"bpDepth":       "only whether it is zero is asked, which is in the key",
		"parenDepth":    "read only for stars; an argument with a star is not kept",
		"stars":         "an argument read with any star is not kept",
		"starAdds":      "the memo's own",
		"suppressed":    "an argument that suppressed an error is not kept",
		"expansions":    "a cache that gives the same answer whenever asked",
		"opens":         "a cache that gives the same answer whenever asked",
		"zeroWidthSet":  "in the key when it can widen a node of the argument, and kept",
		"zeroWidthAt":   "as zeroWidthSet",
		"zeroWidthLine": "as zeroWidthSet",
		"zeroWidthCol":  "as zeroWidthSet",
		"zeroWidthSets": "the memo's own",
		"argMemo":       "the memo's own",
		"argNest":       "the memo's own",
		"argRereads":    "the memo's own",
	}
	for f := range reflect.TypeFor[parser]().Fields() {
		if !inState[f.Name] && handled[f.Name] == "" {
			t.Errorf("parser.%s: add it to argState, or say in this test why the argument memo need not", f.Name)
		}
	}
}
