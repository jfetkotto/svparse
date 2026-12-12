// lrm: A.7.4
// expect: pass
// A path delay is 1, 2, 3, 6 or 12 values, each a min:typ:max.
module m (input a, b, clk, output y, z);
  reg n;
  specify
    (a => y) = 1;
    (a => y) = (1, 2);
    (a => y) = (1, 2, 3);
    (a => y) = (1, 2, 3, 4, 5, 6);
    (a => y) = (1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12);
    (a => y) = (1:2:3);
  endspecify
endmodule
