// lrm: 23.3.3.2 6.5 23.10
// expect: error
// kind: semantic
// error-line: 11
// With an N of 1 the output of u is connected to the element that is assigned.
module d (output logic o);
  assign o = 1;
endmodule
module m #(parameter int N = 0) (output logic [1:0] e);
  assign e[1] = 0;
  d u (.o(e[N]));
endmodule
module top (output logic [1:0] a, b);
  m t (a);
  m #(1) w (b);
endmodule
