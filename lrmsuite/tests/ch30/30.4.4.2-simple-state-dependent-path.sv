// lrm: 30.4.4.2
// expect: pass
module m (input a, en, output y);
  specify
    if (en) (a *> y) = 1;
  endspecify
endmodule
