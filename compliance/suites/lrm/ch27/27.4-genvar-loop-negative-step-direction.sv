// lrm: 27.4
// expect: error
// kind: semantic
// error-line: 8
// The loop variable in the step must be the genvar of the initial assignment.
module m;
  genvar i, j;
  for (i = 0; i < 4; j++) begin : g end
endmodule
