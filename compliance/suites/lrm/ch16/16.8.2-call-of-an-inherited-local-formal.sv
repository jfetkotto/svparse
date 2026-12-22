// lrm: 16.8.2 13.5
// expect: error
// kind: semantic
// error-line: 13
// c is a name alone after b, which has unpacked dimensions but no type of its
// own: both take local, input and int from a, the nearest item with a type
// written (LRM 16.8.2). c is then a local variable, a value: only a task or
// function is called (LRM 13.5, Syntax 13-3).
module m;
  logic clk;
  int v, w [2];
  sequence s(local input int a, b [2], c);
    (1, c = a + b[0]) ##1 c(1);
  endsequence
  assert property (@(posedge clk) s(v, w, v));
endmodule
