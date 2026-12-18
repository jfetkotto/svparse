// lrm: A.2.2.3
// expect: pass
// A delay is one value, or up to three in parentheses, each a min:typ:max.
module m;
  wire #1 w1;
  wire #(1, 2, 3) w4;
  wire #(1:2:3, 4:5:6) w5;
  trireg #(1, 2, 3) tr;
endmodule
