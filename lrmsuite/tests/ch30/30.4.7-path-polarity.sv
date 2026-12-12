// lrm: 30.4.7
// expect: pass
module m (input a, output y, z, w);
  specify
    (a => y) = 1;
    (a +=> z) = 1;
    (a -=> w) = 1;
  endspecify
endmodule
