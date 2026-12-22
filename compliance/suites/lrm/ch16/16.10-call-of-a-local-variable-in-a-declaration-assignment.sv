// lrm: 16.10 13.5
// expect: error
// kind: semantic
// error-line: 11
// y is a local variable of the sequence (LRM 16.10), a value, so the
// declaration assignment of z cannot call it: only a task or function is
// called (LRM 13.5, Syntax 13-3).
module m;
  logic clk, a;
  sequence s;
    int y = 1, z = y(1);
    (a, z = 1) ##1 z == 1;
  endsequence
  assert property (@(posedge clk) s);
endmodule
