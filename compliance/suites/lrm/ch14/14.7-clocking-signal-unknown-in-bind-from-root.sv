// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 18
// The connections of a bound instance are resolved in the target scope (LRM
// 23.11): there cb is the target's clocking block, which declares no signal
// nosuch, though the module that holds the bind has no clocking block.
module top (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
endmodule
module chk (input logic x);
endmodule
module wrap;
  logic clk, a;
  top t (.clk(clk), .a(a));
endmodule
module binder;
  bind $root.wrap.t chk u (.x(cb.nosuch));
endmodule
