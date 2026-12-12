// lrm: 7.6 6.22
// expect: error
// kind: semantic
// error-line: 8
module m;
  int a [3];
  string b [3];
  initial a = b;
endmodule
