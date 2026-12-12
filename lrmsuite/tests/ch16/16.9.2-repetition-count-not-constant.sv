// lrm: 16.9.2
// expect: error
// kind: semantic
// error-line: 7
module m (input logic a);
  int n;
  sequence s; a[*n]; endsequence
endmodule
