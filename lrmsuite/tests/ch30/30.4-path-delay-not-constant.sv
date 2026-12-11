// lrm: 30.5
// expect: error
// kind: semantic
module m (input a, output y);
  int d;
  specify (a => y) = d; endspecify
endmodule
