// lrm: 30.4.4.1
// expect: pass
module m (input a, b, c, output y);
  specify
    if (b & c) (a => y) = 1;
    if (!b) (a => y) = 2;
  endspecify
endmodule
