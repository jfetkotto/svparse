// lrm: 6.19 27.4
// expect: error
// kind: semantic
// error-line: 8
// Each block of the loop has an enum of its own, and in that of 1 both members
// have the value 1.
module top;
  for (genvar i = 0; i < 2; i++) begin : g typedef enum {A = i, B = 1} t; t x; end
endmodule
