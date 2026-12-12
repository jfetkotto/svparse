// lrm: 6.14
// expect: error
// kind: semantic
// error-line: 8
module m;
  chandle h;
  int x;
  initial x = h + 1;
endmodule
