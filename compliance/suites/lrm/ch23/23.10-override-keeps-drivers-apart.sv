// lrm: 23.10 6.5 11.5.3
// expect: pass
// With the default N both would be to e[0], but no instance has it.
module m #(parameter int N = 0) (output logic [3:0] e);
  assign e[0] = 1;
  assign e[N] = 1;
endmodule
module top (output logic [3:0] a, b);
  m #(.N(1)) t (.e(a));
  m u (.e(b));
  defparam u.N = 2;
endmodule
