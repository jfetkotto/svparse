// lrm: 9.2.2.2 11.5.3 23.10
// expect: error
// kind: semantic
// error-line: 8
// With an N of 2 both procedures assign e[2].
module m #(parameter int N = 1) (input logic c, output logic [3:0] e);
  always_comb e[2] = c;
  always_comb e[N] = !c;
endmodule
module top (input logic c, output logic [3:0] a, b);
  m t (c, a);
  m #(2) u (c, b);
endmodule
