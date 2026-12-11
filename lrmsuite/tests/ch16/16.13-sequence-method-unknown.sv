// lrm: 16.13.6
// expect: error
// kind: semantic
module m (input logic clk, a);
  sequence s; @(posedge clk) a; endsequence
  property p; s.nosuch; endproperty
endmodule
