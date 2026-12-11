// lrm: 16.9.2
// expect: error
// kind: semantic
module m (input logic a);
  int n;
  sequence s; a[*n]; endsequence
endmodule
