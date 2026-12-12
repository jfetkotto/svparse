// lrm: 15.5.3
// expect: error
// kind: semantic
// error-line: 7
module m;
  int x;
  initial wait (x.triggered);
endmodule
