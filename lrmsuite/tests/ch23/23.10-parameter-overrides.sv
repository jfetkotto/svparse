// lrm: 23.10 23.10.1 23.10.2 23.10.3
// expect: pass
module sub #(parameter int P = 1, parameter int Q = P * 2) (); endmodule
module top;
  sub #(5) u1 ();
  sub #(5, 6) u2 ();
  sub #(.Q(9)) u3 ();
  sub #(.P(2), .Q(3)) u4 ();
  sub u5 ();
  defparam u5.P = 4;
endmodule
