// lrm: 27.4 6.5
// expect: error
// kind: semantic
// error-line: 8
// Each iteration has a continuous assignment to v.
module top (output logic v);
  for (genvar g = 0; g < 2; g++) begin : l
    assign v = 1;
  end
endmodule
