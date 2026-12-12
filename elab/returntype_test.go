package elab

import "testing"

// A return type given only as a range or "signed" is a logic vector of that
// shape (LRM 13.4.1), not one bit.
func TestImplicitReturnType(t *testing.T) {
	const src = `
module top;
  function automatic [3:0] f4(); f4 = 4'b1010; endfunction
  function automatic [1:0][3:0] f8(); f8 = 8'hA5; endfunction
  function automatic signed [3:0] fs(); fs = 4'b1000; endfunction
  function automatic f1(); f1 = 1'b1; endfunction
  function automatic signed s1(); s1 = 1'b1; endfunction
  function [31:0] log2(input [31:0] val);
    integer i;
    log2 = 0;
    for (i = 0; (32'd1 << i) < val; i = i + 1) log2 = i + 1;
  endfunction
  localparam int W4 = $bits(f4());
  localparam int W8 = $bits(f8());
  localparam int WS = $bits(fs());
  localparam int W1 = $bits(f1());
  localparam int WS1 = $bits(s1());
  localparam int V8 = f8();
  localparam int NEG = (fs() < 0);
  localparam int LOG = log2(256);
endmodule`
	n := mustElab(t, src, Options{}).Tops[0]
	for name, want := range map[string]string{
		"W4": "32'sh00000004", "W8": "32'sh00000008", "WS": "32'sh00000004",
		"W1": "32'sh00000001", "WS1": "32'sh00000001",
		"V8": "32'sh000000a5", "NEG": "32'sh00000001", "LOG": "32'sh00000008",
	} {
		if got := paramStr(n, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}
