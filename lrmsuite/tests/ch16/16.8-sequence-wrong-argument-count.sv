// lrm: 16.8
// expect: error
// kind: semantic
// error-line: 7
module m (input logic a, b);
  sequence s1(x, y); x ##1 y; endsequence
  sequence s2; s1(a); endsequence
endmodule
