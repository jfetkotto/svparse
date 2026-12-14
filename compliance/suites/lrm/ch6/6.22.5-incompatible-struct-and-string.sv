// lrm: 6.22.5
// expect: error
// kind: semantic
// error-line: 8
module m;
  struct { int a; } s;
  string t;
  initial t = s;
endmodule
