// lrm: 30.4.7.1
// expect: pass
module m (input a, output y);
  specify (a => y) = 1; endspecify
endmodule
