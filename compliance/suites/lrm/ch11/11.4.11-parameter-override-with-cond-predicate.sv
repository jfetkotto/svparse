// lrm: 11.2.1 11.4.11
// expect: error
// kind: semantic
// error-line: 12
module sub #(parameter int P = 0) (output int o);
  assign o = P;
endmodule
module m;
  localparam int C = 1;
  localparam int D = 1;
  int o;
  sub #(.P(C &&& D ? 5 : 6)) u (.o(o));
endmodule
