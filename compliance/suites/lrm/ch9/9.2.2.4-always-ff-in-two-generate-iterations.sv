// lrm: 9.2.2.4 9.2.2.2 27.4
// expect: error
// kind: semantic
// error-line: 9
// Each iteration has an always_ff of its own (27.4), and v is assigned by those of the
// first two.
module top(input logic clk, d, output logic v);
  for (genvar i = 0; i < 4; i++)
    always_ff @(posedge clk) if (i < 2) v <= d;
endmodule
