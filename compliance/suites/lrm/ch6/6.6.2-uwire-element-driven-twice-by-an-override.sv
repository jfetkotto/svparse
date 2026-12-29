// lrm: 6.6.2 23.10
// expect: error
// kind: semantic
// error-line: 9
// With an N of 0 the net e[0] has two drivers.
module m #(parameter int N = 1) (output logic o);
  uwire [1:0] e;
  assign e[0] = 1;
  assign e[N] = 0;
  assign o = ^e;
endmodule
module top (output logic a, b);
  m t (a);
  m #(0) u (b);
endmodule
