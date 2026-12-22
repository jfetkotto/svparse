// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 12
// A scope randomize has no object whose class a name could resolve into (LRM
// 18.7), so cb in its constraints is the module's clocking block, which
// declares no signal nope. The identifier list after with is itself illegal
// on a scope randomize (LRM 18.7, footnote 43 of Syntax 18-10).
module m (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
  int x, ok;
  initial ok = randomize(x) with (cb) { x < cb.nope; };
endmodule
