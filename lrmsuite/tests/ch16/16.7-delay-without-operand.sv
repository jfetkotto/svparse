// lrm: 16.7 16.9
// expect: error
// kind: syntax
// error-line: 6
module m (input logic a);
  sequence s; a ##1; endsequence
endmodule
