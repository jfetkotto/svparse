// lrm: 15.5.3
// expect: error
// kind: semantic
module m;
  int x;
  initial wait (x.triggered);
endmodule
