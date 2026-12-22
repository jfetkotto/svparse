// lrm: 16.10 13.5
// expect: error
// kind: semantic
// error-line: 11
// x is a local variable of the sequence (LRM 16.10), a value: only a task or
// function is called (LRM 13.5, Syntax 13-3).
module m;
  logic clk, a;
  sequence s;
    int x;
    (1, x = a) ##1 x(1);
  endsequence
  assert property (@(posedge clk) s);
endmodule
