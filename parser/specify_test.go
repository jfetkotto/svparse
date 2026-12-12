package parser

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

const specifyModule = `module m (input a, b, en, clk, d, output q, r);
  reg ntf;
  specify
    specparam tr = 1, tf = 2;
    pulsestyle_onevent q, r;
    noshowcancelled q;
    (a => q) = 1;
    (a, b *> q, r) = (tr, tf);
    (a +=> q) = (1:2:3, 4:5:6, 7);
    (a - => q) = (tr + 1) * 2, tf;
    (b -*> q) = (1, 2, 3, 4, 5, 6);
    (posedge clk => (q +: d)) = (1, 2);
    (negedge clk *> (q, r : d)) = 1;
    if (en && a) (a => q) = 1;
    ifnone (a => q) = 2;
    (a[0] => q) = 1;
    $setup(d, posedge clk, 1, ntf);
    $hold(posedge clk &&& en, d, 1);
    $setuphold(posedge clk, d, 1, 1, ntf, , , dclk, dd);
    $width(edge [01, x1] clk, 3);
    $period(posedge clk, 10);
    $nochange(posedge clk, d, 0, 0);
  endspecify
endmodule`

func TestSpecifyBlockTree(t *testing.T) {
	toks, _ := preprocessor.Preprocess("s.sv", specifyModule, nil)
	f, errs := Parse("s.sv", toks)
	if len(errs) != 0 {
		t.Fatalf("errors: %v", errs)
	}
	var b strings.Builder
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.PathDecl:
			b.WriteString(ast.Dump(n))
			return false
		case *ast.TimingCheck:
			b.WriteString(n.Name)
			for _, a := range n.Args {
				b.WriteString(" " + a.Edge + strings.Join(a.Descriptors, "/"))
				if a.X == nil {
					b.WriteString("-")
				}
				if a.Cond != nil {
					b.WriteString("&")
				}
				b.WriteString(".")
			}
			b.WriteString("\n")
		}
		return true
	})
	got := b.String()
	for _, want := range []string{
		"path => inputs=1 outputs=1 delays=1",
		"path *> inputs=2 outputs=2 delays=2",
		"path +=> inputs=1 outputs=1 delays=3",
		"path -=> inputs=1 outputs=1 delays=2",
		"path -*> inputs=1 outputs=1 delays=6",
		"path => edge=posedge data-polarity=+ inputs=1 outputs=1 data delays=2",
		"path *> edge=negedge inputs=1 outputs=2 data delays=1",
		"path => if inputs=1",
		"path => ifnone inputs=1",
		"$setup . posedge. . .\n",
		"$hold posedge&. . .\n",
		"$setuphold posedge. . . . . -. -. . .\n",
		"$width edge01/x1. .\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func TestBadSpecifyAndCheckerAreReported(t *testing.T) {
	wrap := func(item string) string { return "module m; specify " + item + " endspecify endmodule" }
	mustReport(t,
		wrap("garbage;"),
		wrap("(a q) = 1;"),
		wrap("(a => q) = ;"),
		wrap("(a => q) = (1, 2, 3, 4);"),
		wrap("(a => q) = 1 )"),
		wrap("(a => ) = 1;"),
		wrap("$setup(d, clk);"),
		wrap("$setup(d, , 1);"),
		wrap("$nothing(d);"),
		wrap("assign a = b;"),
		"module m; specify (a => q) = 1; endmodule",
		"checker c (input a) ); endchecker",
		"checker c; endchecker : d",
		"checker c; assign x = ; endchecker",
		"checker c;",
	)
}

func TestCheckerDeclarations(t *testing.T) {
	for _, src := range []string{
		"checker c (event clk, input bit a, output bit b = 0); endchecker : c",
		"checker c (sequence s, property p, untyped u); rand bit r; bit v;\n" +
			"default clocking cb @(posedge clk); endclocking\n default disable iff u;\n" +
			"initial v <= 0; always_ff @(posedge clk) v <= r; assign x = v; a1: assert property (p);\n" +
			"for (genvar i = 0; i < 2; i++) begin : g assume property (p); end\n" +
			"checker d; endchecker\n function int f(); return 1; endfunction\n endchecker",
		"module m; checker c(x); endchecker c c1(a); endmodule",
	} {
		if _, n := parseSource("c.sv", src); n != 0 {
			t.Errorf("%d errors: %s", n, src)
		}
	}
}
