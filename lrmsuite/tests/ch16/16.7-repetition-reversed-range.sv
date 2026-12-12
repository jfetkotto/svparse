// lrm: 16.9.2
// expect: error
// kind: semantic
// error-line: 6
module m (input logic a);
  sequence s; a[*3:1]; endsequence
endmodule
