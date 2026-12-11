// lrm: 16.9.1
// expect: error
// kind: semantic
module m (input logic a, b);
  sequence s; a ##[3:1] b; endsequence
endmodule
