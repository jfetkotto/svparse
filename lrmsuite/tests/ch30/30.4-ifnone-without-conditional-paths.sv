// lrm: 30.4.4.4
// expect: pass
module m (input a, output y);
  specify ifnone (a => y) = 1; endspecify
endmodule
