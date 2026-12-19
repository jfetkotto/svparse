// lrm: 5.6.1 3.13
// expect: error
// kind: semantic
// error-line: 7
module m;
  int \a ;
  int a;
  initial a = 1;
endmodule
