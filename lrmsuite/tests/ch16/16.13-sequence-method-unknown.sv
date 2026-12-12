// lrm: 16.13.6
// expect: error
// kind: semantic
// error-line: 7
module m (input logic clk, a);
  sequence s; @(posedge clk) a; endsequence
  property p; s.nosuch; endproperty
endmodule
