// lrm: 30.4.6
// expect: pass
module m (input a, b, output y, z);
  specify
    (a, b *> y, z) = 1;
  endspecify
endmodule
