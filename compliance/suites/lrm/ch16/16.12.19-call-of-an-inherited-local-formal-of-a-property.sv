// lrm: 16.12.19 16.8.2 13.5
// expect: error
// kind: semantic
// error-line: 11
// The rules of 16.8.2 apply to a named property's formals (LRM 16.12.19), so c,
// a name alone after the local variable formal b, is a local variable formal
// too: a value, not a task or function (LRM 13.5).
module m;
  logic clk, a;
  property p1(local input int b, c);
    (a, b = 1) |-> c(1) == 1;
  endproperty
  assert property (@(posedge clk) p1(1, 2));
endmodule
