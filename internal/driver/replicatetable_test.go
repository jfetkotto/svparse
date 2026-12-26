package driver

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// byLine checks and elaborates src and returns its diagnostics by line.
func byLine(t *testing.T, src string) map[int][]diag.Diagnostic {
	t.Helper()
	toks, _ := preprocessor.Preprocess("t.sv", src, nil)
	f, errs := parser.Parse("t.sv", toks)
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	c := sema.NewCompilation(sema.Options{SingleUnit: true})
	c.AddFile(f)
	ds := append(c.Model().CheckStatements(), c.Model().CheckNames()...)
	_, eds := elab.Elaborate(context.Background(), c, elab.Options{CheckAssignments: true})
	out := map[int][]diag.Diagnostic{}
	for _, d := range append(ds, eds...) {
		out[d.Range.Line] = append(out[d.Range.Line], d)
	}
	return out
}

// braces is an operand of a concatenation or replication, or one of them, and
// what the LRM says of it. It knows nothing of how svparse decides that.
type braces struct {
	text string // as written
	// isString is an expression of type string; literal is a string literal or
	// is made of them alone, which "shall behave as" integral values (LRM Table
	// 6-9); any other is a vector.
	isString, literal bool
	// none is a size of zero: a multiplier of zero "is considered to have a size
	// of zero and is ignored" (LRM 11.4.12.1).
	none    bool
	illegal bool
	// variable is what is no constant expression.
	variable bool
	bits     string // the value as a vector, a byte a character
}

// chars is the value as a string, which has no "\\0" (LRM 6.16).
func (x braces) chars() string { return strings.ReplaceAll(x.bits, "\x00", "") }

func concatOf(xs ...braces) braces {
	out := braces{literal: true, none: true}
	texts := make([]string, len(xs))
	zeroVector := false
	for i, x := range xs {
		texts[i] = x.text
		out.isString = out.isString || x.isString // LRM 11.4.12.2
		out.literal = out.literal && x.literal
		out.none = out.none && x.none
		out.illegal = out.illegal || x.illegal
		out.variable = out.variable || x.variable
		zeroVector = zeroVector || x.none && !x.isString && !x.literal
		out.bits += x.bits
	}
	out.text = strings.Join(texts, ", ")
	if zeroVector && out.none {
		// It "shall appear only within a concatenation in which at least one of
		// the operands of the concatenation has a positive size" (LRM
		// 11.4.12.1).
		out.illegal = true
	}
	if out.isString {
		out.literal, out.bits = false, out.chars()
	}
	return out
}

// multiplier is a count as written, and its value.
type multiplier struct {
	text     string
	n        int
	variable bool
}

func replicationOf(m multiplier, xs ...braces) braces {
	out := concatOf(xs...)
	out.text = "{" + m.text + "{" + out.text + "}}"
	out.bits = strings.Repeat(out.bits, m.n)
	if m.variable {
		out.variable = true
		if !out.isString && !out.literal {
			out.illegal = true // "a constant expression" (LRM 11.4.12.1)
		}
		// "If multiplier is nonconstant, then any operands that are string
		// literals shall be converted to string type" (LRM Table 6-9). Its size is
		// not known.
		out.isString, out.literal, out.none = true, false, false
		out.bits = out.chars()
	} else if m.n == 0 {
		out.none = true
	}
	return out
}

// value is what x gives to a target, or false if it may not be assigned to it.
func (x braces) value(toString bool) (string, bool) {
	switch {
	case x.illegal, x.none && !x.isString && !x.literal:
		return "", false
	case toString:
		return x.chars(), x.isString || x.literal // else it needs a cast (LRM 6.16)
	}
	// A string needs a cast (LRM 6.22.4), and a replication of zero strings is
	// one: its result "shall be of string type and shall be the empty string"
	// (LRM Table 6-9).
	return x.bits, !x.isString && !x.none
}

// braceForms are all concatenations of one or two operands, replications of
// them and "{q, {n{...}}}", with replications among the operands too.
func braceForms(counts []multiplier) []braces {
	atoms := []braces{
		{text: `"a"`, literal: true, bits: "a"},
		{text: `""`, literal: true, bits: "\x00"}, // 8'b0 as a vector (LRM 5.9)
		{text: "8'h41", bits: "A"},
		{text: "S", isString: true, bits: "s"},
		{text: "b", variable: true, bits: "b"},
	}
	ones := append([]braces{}, atoms...)
	for _, m := range counts {
		for _, x := range atoms {
			ones = append(ones, replicationOf(m, x))
		}
	}
	var lists [][]braces
	for _, y := range ones {
		lists = append(lists, []braces{y})
		for _, x := range atoms {
			lists = append(lists, []braces{x, y})
		}
	}
	braced := func(xs ...braces) braces {
		x := concatOf(xs...)
		x.text = "{" + x.text + "}"
		return x
	}
	var out []braces
	for _, x := range ones {
		out = append(out, braced(x))
		for _, y := range ones {
			out = append(out, braced(x, y))
		}
	}
	for _, m := range counts {
		for _, l := range lists {
			r := replicationOf(m, l...)
			out = append(out, r, braced(atoms[0], r), braced(atoms[2], r))
		}
	}
	return out
}

// Every short form of a concatenation and a replication is legal, has the type
// and has the value that the LRM gives it (LRM Table 6-9, 11.4.12.1, 11.4.12.2).
func TestTableOfReplications(t *testing.T) {
	const decls = "module m; localparam string S = \"s\"; localparam int Z = 0;\n"
	forms := 0
	for _, zero := range []string{"0", "Z"} {
		counts := []multiplier{{zero, 0, false}, {"1", 1, false}, {"2", 2, false}, {"i", 2, true}, {"j", 0, true}}
		for _, toString := range []bool{true, false} {
			typ := "bit [63:0]"
			if toString {
				typ = "string"
			}
			for _, how := range []string{"parameter", "function", "initial"} {
				if how == "initial" && zero == "Z" {
					// Not judged where no constant is needed (see docs/roadmap.md).
					continue
				}
				var src strings.Builder
				src.WriteString(decls)
				type row struct {
					braces
					legal bool
				}
				var rows []row
				for i, x := range braceForms(counts) {
					v, legal := x.value(toString)
					want := fmt.Sprintf("64'h%x", "\x00"+v[max(0, len(v)-8):])
					if toString {
						want = fmt.Sprintf("%q", v)
					}
					differs := fmt.Sprintf(" != %s) $warning(\"v\");\n", want)
					switch how {
					case "parameter":
						legal = legal && !x.variable
						fmt.Fprintf(&src, "localparam %s R%d = %s; if (R%d%s", typ, i, x.text, i, differs)
					case "function":
						fmt.Fprintf(&src, "function automatic %s f%d(); int i, j; byte b; i = 2; b = \"b\"; return %s; endfunction localparam %s R%d = f%d(); if (R%d%s", typ, i, x.text, typ, i, i, i, differs)
					case "initial":
						fmt.Fprintf(&src, "initial begin automatic %s v; automatic int i, j; automatic byte b; v = %s; end\n", typ, x.text)
					}
					rows = append(rows, row{x, legal})
				}
				src.WriteString("endmodule")
				ds := byLine(t, src.String())
				bad := 0
				for i, r := range rows {
					if how == "initial" && toString && !r.illegal && !r.isString && !r.literal && !r.none {
						continue // a vector to a string: not reported in a statement (see docs/roadmap.md)
					}
					forms++
					rejected, wrong := false, false
					at := map[ast.Position]string{}
					for _, d := range ds[i+strings.Count(decls, "\n")] {
						if d.Severity != diag.Error {
							wrong = wrong || strings.HasPrefix(d.Message, "$warning")
							continue
						}
						// Checking and elaborating may find the same error, which is
						// then shown once.
						if was, ok := at[d.Range]; ok && d.Clause == "11.4.12.1" && was != d.Message {
							t.Errorf("%s %s = %s: %q and %q in one place", how, typ, r.text, was, d.Message)
						}
						rejected, at[d.Range] = true, d.Message
					}
					if rejected == r.legal || wrong && r.legal {
						if bad++; bad <= 10 {
							t.Errorf("%s %s = %s: legal %v, but rejected %v, wrong value %v", how, typ, r.text, r.legal, rejected, wrong)
						}
					}
				}
				if bad > 10 {
					t.Errorf("%s %s: %d of %d", how, typ, bad, len(rows))
				}
			}
		}
	}
	t.Logf("%d forms", forms)
}

// A replication of zero may be the empty string if the type of an operand is not
// known, as that of a type parameter is, which may be string (LRM Table 6-9).
func TestZeroReplicationOfAnUnknownType(t *testing.T) {
	ds := byLine(t, `module leaf; string str; endmodule
interface ifc #(type T = string); T t; endinterface
class C #(type T = string); T t;
function void f(); string r; r = {0{t}}; r = {{0{t}}}; r = {{0{t}}, {0{"a"}}}; endfunction
endclass
module m #(type T = string); leaf u(); ifc i(); string s; T x; C#(string) c;
initial begin
s = {0{u.str}}; s = {{0{u.str}}}; s = {0{i.t}}; s = {{0{i.t}}}; s = {0{x}}; s = {{0{x}}};
$display({0{u.str}}, {{0{u.str}}}, {0{x}}, {{0{c.t}}}, {0{c.t}});
end
endmodule`)
	for line, list := range ds {
		for _, d := range list {
			if d.Clause == "11.4.12.1" || d.Clause == "6.16" {
				t.Errorf("line %d: %v", line, d)
			}
		}
	}
}
