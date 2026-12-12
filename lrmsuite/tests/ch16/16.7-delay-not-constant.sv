// lrm: 16.9.1
// expect: error
// kind: semantic
// error-line: 7
module m (input logic a, b);
  int n;
  sequence s; a ##n b; endsequence
endmodule
