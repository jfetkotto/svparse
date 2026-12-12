// lrm: 12.5
// expect: error
// kind: syntax
// error-line: 7 8
module m;
  int r, s;
  initial case (s) 0: r = 1;
endmodule
