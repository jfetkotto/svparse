// lrm: 30.5.1
// expect: pass
module m (input a, output y);
  specify
    (a => y) = (1, 2);
    (a *> y) = (1, 2, 3);
  endspecify
endmodule
