package lint

import (
	"strings"
	"testing"
)

// A finding in a macro body is reported where the macro was used, with the
// body as related information, once for each use (LRM 22.5.1).
func TestFindingAtMacroUse(t *testing.T) {
	src := "`define DECL logic [3:0] n; logic [7:0] w; always_comb n = w;\n" +
		"module m;\n" +
		"  `DECL\n" +
		"endmodule\n" +
		"module k;\n" +
		"  // svparse: disable-next-line=width-truncation\n" +
		"  `DECL\n" +
		"endmodule\n"
	ds := analyze(t, "test.sv", src, only("width-truncation"))
	if len(ds) != 1 {
		t.Fatalf("got %d findings, want 1 (the second use is suppressed): %v", len(ds), ds)
	}
	d := ds[0]
	if d.Range.Line != 2 || d.Range.Character != 2 || d.Range.Expansion != nil {
		t.Errorf("at %+v, want the use on line 3", d.Range)
	}
	if len(d.Related) == 0 || d.Related[0].Range.Line != 0 || !strings.Contains(d.Related[0].Message, "expanded from macro `DECL") {
		t.Errorf("related %+v, want the body", d.Related)
	}
}

// The unused declarations one macro use makes are one finding, counting the
// rest; each use gets its own.
func TestGroupedMacroDeclarations(t *testing.T) {
	src := "`define PARAMS localparam int A = 1; localparam int B = 2; localparam int C = 3;\n" +
		"module m(output int o);\n" +
		"  `PARAMS\n" +
		"  assign o = A;\n" +
		"endmodule\n" +
		"module k(output int o);\n" +
		"  `PARAMS\n" +
		"  assign o = 0;\n" +
		"endmodule\n"
	ds := analyze(t, "test.sv", src, only("unused-parameter"))
	var got []string
	for _, d := range ds {
		got = append(got, d.Range.File+":"+string(rune('1'+d.Range.Line))+": "+d.Message)
	}
	want := []string{
		"test.sv:3: parameter \"B\" is never used (and 1 more from this use of `PARAMS)",
		"test.sv:7: parameter \"A\" is never used (and 2 more from this use of `PARAMS)",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
