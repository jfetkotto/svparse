package driver

import (
	"context"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// wideExprs makes random expressions with W, a vector, among their operands.
type wideExprs struct{ *rand.Rand }

func (g wideExprs) pick(from ...string) string { return from[g.Intn(len(from))] }

func (g wideExprs) leaf() string {
	return g.pick("8'shfb", "8'hfb", "4'sb1000", "(-3)", "5", "'1", "'0", "'x", "1'b1", "1'sb1", "8'hx1", "8'shxf", "4'bz01x", "N", "U",
		"64'hdeadbeefcafef00d", "64'sh8000000000000001", "0", "16'h4141", "8'(N)", "t2'(U)")
}

// wide is an expression with W for its width.
func (g wideExprs) wide(depth int) string {
	e, o := g.expr(depth-1), g.expr(depth-1)
	return g.pick("(0 ? W : "+e+")", "(1 ? "+e+" : W)", "(0 ? $signed(W) : "+e+")", "(0 ? signed'(W) : "+e+")", "(P ? "+e+" : 0 ? W : "+o+")",
		"$signed(0 ? W : "+e+")", "$unsigned(0 ? $signed(W) : "+e+")", "(1'bx ? (0 ? W : "+e+") : "+o+")", "W")
}

func (g wideExprs) expr(depth int) string {
	if depth <= 0 {
		return g.leaf()
	}
	a, b := g.expr(depth-1), g.expr(depth-1)
	if g.Intn(2) == 0 {
		a = g.wide(depth)
	}
	if g.Intn(3) == 0 {
		b = g.wide(depth)
	}
	switch g.Intn(12) {
	case 0:
		return a
	case 1, 2, 3:
		return "(" + a + " " + g.pick("+", "-", "*", "/", "%", "&", "|", "^", "~^") + " " + b + ")"
	case 4, 5:
		return "(" + a + " " + g.pick("==", "!=", "===", "!==", "==?", "!=?", "<", "<=", ">", ">=") + " " + b + ")"
	case 6:
		return "(" + a + " " + g.pick("&&", "||", "->", "<->") + " " + b + ")"
	case 7:
		return "(" + a + " " + g.pick("<<", ">>", "<<<", ">>>") + " " + g.pick("0", "1", "3", "7", "31", "3'bx01", "-1", "(0 ? W : 2)", "(0 ? W : -1)") + ")"
	case 8:
		return "(" + g.pick("+", "-", "~", "!", "&", "~&", "|", "~|", "^", "~^") + " " + a + ")"
	case 9:
		return "(" + g.expr(depth-1) + " ? " + a + " : " + b + ")"
	case 10:
		return "(" + a + " inside {" + b + ", [" + g.expr(depth-1) + ":" + g.wide(depth) + "]})"
	}
	return strings.ReplaceAll(g.pick("$countones(A)", "$onehot(A)", "$onehot0(A)", "$isunknown(A)", "$clog2(A)", "(A ** 2)",
		"{(0 ? W : A), 8'h3}", "{8'h3, t2'(A)}", "f(A)", "int'(A)", "t1'(A)"), "A", a)
}

const wideDecls = `module m; parameter P = 0; localparam logic signed [7:0] N = -5; localparam logic [7:0] U = 251;
typedef logic signed [99:0] t1; typedef logic [6:0] t2;
function automatic int f(int a); return a; endfunction
`

// check is module items, on one line, that report "same" if the expression has
// one value in one use with W at two widths, and "differ" if not; or, in a
// generate case, the branch taken at each width.
func (g wideExprs) check(i int) string {
	e := g.wide(3)
	if g.Intn(2) == 0 {
		e = g.expr(3)
	}
	at := func(s string) (string, string) {
		s = strings.ReplaceAll(s, "E", e)
		return strings.ReplaceAll(s, "W", "{200000{8'h41}}"), strings.ReplaceAll(s, "W", "{400{8'h41}}")
	}
	const verdict = ` $warning("same"); else $error("differ");`
	switch g.Intn(5) {
	case 0:
		wide, small := at("E")
		return fmt.Sprintf("localparam A%d = %s; localparam B%d = %s; if (t1'(A%d) === t1'(B%d))", i, wide, i, small, i, i) + verdict
	case 1:
		wide, small := at(`case (E) ` + g.leaf() + `: $warning("one"); ` + g.leaf() + `: $warning("two"); default: $warning("none"); endcase`)
		return wide + " " + small
	}
	wide, small := at(g.pick("t1'(E)", "t2'(E)", "int'(E)", "f(E)", "(E ? 1 : 2)", "t1'(1.5 * (E))", "$rtoi(E)", "$realtobits(E)",
		`$sformatf("%0d", E)`, `$sformatf("%0h", E)`, `$sformatf("%c", E)`, "t1'({E, 8'h7})", "t1'(8'h7 + (E))"))
	return "if (" + wide + " === " + small + ")" + verdict
}

// What an expression gives beside an operand of 1600000 bits is what it gives
// beside one of 3200 bits, unless svparse says that it cannot tell.
func TestRandomWideExpressions(t *testing.T) {
	const n, batch = 1000, 100
	g := wideExprs{rand.New(rand.NewSource(1))}
	same, limits := 0, 0
	for i := 0; i < n; i += batch {
		lines := make([]string, batch)
		for k := range lines {
			lines[k] = g.check(i + k)
		}
		src := wideDecls + strings.Join(lines, "\n") + "\nendmodule"
		toks, _ := preprocessor.Preprocess("w.sv", src, nil)
		f, errs := parser.Parse("w.sv", toks)
		if len(errs) != 0 {
			t.Fatal(errs)
		}
		c := sema.NewCompilation(sema.Options{SingleUnit: true})
		c.AddFile(f)
		ds := append(c.Model().CheckStatements(), c.Model().CheckNames()...)
		_, eds := elab.Elaborate(context.Background(), c, elab.Options{CheckAssignments: true})
		got := make([][]string, batch)
		for _, d := range append(ds, eds...) {
			k := d.Range.Line - strings.Count(wideDecls, "\n")
			got[k] = append(got[k], d.Message)
		}
		for k, msgs := range got {
			limit := slices.ContainsFunc(msgs, func(s string) bool { return s+" ()" == noIntegral })
			switch {
			case limit && !slices.ContainsFunc(msgs, func(s string) bool { return s+" ()" != noIntegral && !strings.HasPrefix(s, "$warning") }):
				limits++
			case len(msgs) == 1 && msgs[0] == "$warning: same", len(msgs) == 2 && msgs[0] == msgs[1] && strings.HasPrefix(msgs[0], "$warning"):
				same++
			default:
				t.Errorf("%s\n%q", lines[k], msgs)
			}
		}
	}
	t.Logf("%d the same, %d limits", same, limits)
	if same < n/3 || limits == 0 {
		t.Error("the expressions test too little")
	}
}
