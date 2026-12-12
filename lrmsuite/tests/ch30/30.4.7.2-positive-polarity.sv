// lrm: 30.4.7.2
// expect: pass
module m (input a, output y);
  specify (a +*> y) = 1; endspecify
endmodule
