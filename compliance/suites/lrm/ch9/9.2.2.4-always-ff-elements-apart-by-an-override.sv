// lrm: 9.2.2.4 9.2.2.2 11.5.3 23.10
// expect: pass
// Each process has elements of its own in every instance.
module m #(parameter int N = 0) (input logic c, output logic [7:0] e);
  always_ff @(posedge c) e[0] <= 1;
  always_ff @(posedge c) e[N] <= 1;
  always_comb for (int i = N + 1; i < 8; i++) e[i] = c;
endmodule
module top (input logic c, output logic [7:0] a, b);
  m #(1) t (c, a);
  m #(3) u (c, b);
endmodule
