// lrm: 23.11 20.10.1
// expect: error
// kind: semantic
// error-line: 8
// Only a and b, not c, have the instance of check.
module check #(parameter int P = 1) ();
  if (P == 4) $error("c is not in the list");
  if (P == 3) $error("b is");
endmodule
module target #(parameter int N = 1) ();
endmodule
module top;
  target #(2) a ();
  target #(3) b ();
  target #(4) c ();
endmodule
bind target : top.a, top.b check #(N) u ();
