// lrm: 30.5.2
// expect: pass
module m (input a, output y);
  specify (a => y) = (1, 2, 3, 4, 5, 6); endspecify
endmodule
