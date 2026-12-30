// lrm: 23.10 6.5 11.5.3
// expect: error
// kind: semantic
// error-line: 8
// With the N of u both assignments are to e[0].
module m #(parameter int N = 1) (output logic [3:0] e);
  assign e[0] = 1;
  assign e[N] = 1;
endmodule
module top (output logic [3:0] a, b);
  m t (.e(a));
  m #(.N(0)) u (.e(b));
endmodule
