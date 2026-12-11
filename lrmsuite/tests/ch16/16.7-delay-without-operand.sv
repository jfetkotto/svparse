// lrm: 16.7 16.9
// expect: error
// kind: syntax
module m (input logic a);
  sequence s; a ##1; endsequence
endmodule
