// lrm: 27.4 6.5 11.5.3
// expect: pass
// The genvar has a value in each iteration, and N ends the loop before e[3].
module m #(parameter int N = 4) (output logic [3:0] e);
  for (genvar g = 0; g < N; g++) begin : l
    assign e[g] = 1;
  end
  assign e[3] = 0;
endmodule
module top (output logic [3:0] a);
  m #(.N(3)) u (.e(a));
endmodule
