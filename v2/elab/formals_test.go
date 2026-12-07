package elab

import (
	"strings"
	"testing"
)

// A multiple concatenation written as a pattern item is one value (LRM
// 11.4.12.1), unlike the pattern replication "'{N{x}}" (LRM 10.9.1).
func TestPatternItemConcatenation(t *testing.T) {
	d := mustElab(t, `module top;
  typedef struct { int idx; bit [31:0] pc [3:0]; } st_B;
  localparam int W = 12;
  localparam bit [31:0] A1 [4] = '{0, {12{1'b1}}, 0, 0};
  localparam bit [31:0] A3 [4] = '{0, {12'hfff}, 0, 0};
  localparam bit [31:0] A4 [4] = '{4{7}};
  localparam bit [31:0] A5 [1] = '{{12{1'b1}}};
  localparam bit [31:0] A6 [1] = '{{12'hfff}};
  localparam st_B B = '{idx: 1, pc: '{0, {W{1'b1}}, 0, 0}};
  localparam st_B C = '{idx: 1, pc: '{0, {12'hfff}, 0, 0}};
endmodule
`, Options{})
	top := d.Find("top")
	for a, b := range map[string]string{"A1": "A3", "A5": "A6", "B": "C"} {
		if x, y := paramStr(top, a), paramStr(top, b); x != y || x == "<invalid>" {
			t.Errorf("%s = %s, %s = %s", a, x, b, y)
		}
	}
	if got := paramStr(top, "A4"); got == "<invalid>" {
		t.Errorf("A4 = %s", got)
	}
}

// A formal with no direction or type takes the previous formal's (LRM 13.3).
func TestFormalInheritance(t *testing.T) {
	d := mustElab(t, `module top;
  function automatic int sum(int a, b); return a + b; endfunction
  function automatic byte low(int a, b); return b[7:0]; endfunction
  function automatic int named(int port, pin); return pin; endfunction
  function automatic int own(int a, input b); return b; endfunction
  function automatic int bare(input a, b); return b + 0; endfunction
  localparam int S = sum(2, 3);
  localparam int L = low(2, 3);
  localparam int N = named(.port(0), .pin(11));
  localparam int O = own(2, 3);
  localparam int B = bare(2, 3);
endmodule
`, Options{})
	top := d.Find("top")
	for name, want := range map[string]string{
		"S": "32'sh00000005", "L": "32'sh00000003", "N": "32'sh0000000b",
		// b has its own direction, or nothing to inherit: it is 1-bit logic.
		"O": "32'sh00000001", "B": "32'sh00000001",
	} {
		if got := paramStr(top, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}

func TestInheritedOutputIsNotConstant(t *testing.T) {
	_, ds := elaborate(t, `module top;
  function automatic int f(output int a, b); return 1; endfunction
  localparam int X = f(1, 2);
endmodule
`, Options{})
	if len(ds) == 0 {
		t.Fatal("a constant function with output arguments was accepted")
	}
}

func TestSelectOfScalarSaysWhy(t *testing.T) {
	_, ds := elaborate(t, `module top;
  localparam logic L = 1'b1;
  localparam byte X = L[7:0];
endmodule
`, Options{})
	for _, d := range ds {
		if strings.Contains(d.Message, "cannot select bits") {
			return
		}
	}
	t.Fatalf("diagnostics: %v", ds)
}
