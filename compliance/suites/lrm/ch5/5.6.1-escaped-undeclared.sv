// lrm: 5.6.1 23.9
// expect: error
// kind: semantic
// error-line: 8
module m;
  int \a ;
  int y;
  initial y = \b + a;
endmodule
