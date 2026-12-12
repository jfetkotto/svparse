// lrm: 23.10.4
// expect: pass
module sub #(parameter int P = 1) ();
  localparam int Q = P + 1;
  if (Q > 100) $error("never");
endmodule
module top;
  localparam int N = 3;
  sub #(N) u ();
endmodule
