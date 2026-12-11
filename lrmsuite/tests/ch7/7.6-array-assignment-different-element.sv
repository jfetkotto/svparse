// lrm: 7.6 6.22
// expect: error
// kind: semantic
module m;
  int a [3];
  string b [3];
  initial a = b;
endmodule
