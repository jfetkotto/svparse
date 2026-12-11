// lrm: 30.3
// expect: pass
module m (input a, output y);
  specparam D = 3;
  specify (a => y) = D; endspecify
endmodule
