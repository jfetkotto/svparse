// lrm: 27.4 6.5 23.10
// expect: error
// kind: semantic
// error-line: 10
// With an N of 4 the loop assigns e[3] too.
module m #(parameter int N = 3) (output logic [3:0] e);
  for (genvar g = 0; g < N; g++) begin : l
    assign e[g] = 1;
  end
  assign e[3] = 0;
endmodule
module top (output logic [3:0] a);
  m #(.N(4)) u (.e(a));
endmodule
