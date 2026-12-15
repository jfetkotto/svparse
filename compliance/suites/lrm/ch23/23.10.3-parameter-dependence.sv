// lrm: 23.10.3 23.10
// expect: pass
// A parameter defaulting to an expression of another follows an override of
// that one, unless it is overridden itself.
module sub #(parameter int P = 1, parameter int Q = P * 2, parameter int WANT = 2) ();
  if (Q != WANT) $error("Q is %0d, not %0d", Q, WANT);
endmodule
module top;
  sub #(.P(5), .WANT(10)) a ();
  sub #(.P(5), .Q(3), .WANT(3)) b ();
endmodule
