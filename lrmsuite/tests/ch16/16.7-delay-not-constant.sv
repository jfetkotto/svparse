// lrm: 16.9.1
// expect: error
// kind: semantic
module m (input logic a, b);
  int n;
  sequence s; a ##n b; endsequence
endmodule
