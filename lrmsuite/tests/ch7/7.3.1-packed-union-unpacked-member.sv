// lrm: 7.3.1
// expect: error
// kind: semantic
// error-line: 6
module m;
  union packed { int a [2]; } u;
endmodule
