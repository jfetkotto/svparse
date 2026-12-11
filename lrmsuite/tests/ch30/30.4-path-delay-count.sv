// lrm: 30.5
// expect: error
// kind: semantic
module m (input a, output y);
  specify (a => y) = (1, 2, 3, 4); endspecify
endmodule
