// lrm: 18.6
// expect: error
// kind: semantic
// error-line: 7
module m;
  int x;
  initial void'(x.randomize());
endmodule
