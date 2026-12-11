// lrm: 16.8
// expect: error
// kind: semantic
module m (input logic a);
  sequence s; a ##1 nosuch; endsequence
endmodule
