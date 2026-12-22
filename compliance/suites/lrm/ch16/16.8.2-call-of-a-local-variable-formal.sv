// lrm: 16.8.2 13.5
// expect: error
// kind: semantic
// error-line: 11
// A local variable formal argument is a local variable (LRM 16.8.2), a value:
// only a task or function is called (LRM 13.5, Syntax 13-3).
module m;
  logic clk;
  int v;
  sequence s(local input int a);
    (1, a = v) ##1 a(1);
  endsequence
  assert property (@(posedge clk) s(v));
endmodule
