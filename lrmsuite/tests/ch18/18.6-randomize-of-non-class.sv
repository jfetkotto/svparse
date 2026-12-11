// lrm: 18.6
// expect: error
// kind: semantic
module m;
  int x;
  initial void'(x.randomize());
endmodule
