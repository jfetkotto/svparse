// lrm: 13.5
// expect: error
// kind: semantic
// error-line: 9
// P is a parameter, not a function (Syntax 13-3).
module m;
  parameter int P = 1;
  int x;
  initial x = P(1);
endmodule
