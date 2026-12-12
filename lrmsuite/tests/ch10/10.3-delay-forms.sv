// lrm: 10.3.3
// expect: pass
module m;
  logic a;
  wire w1, w2, w3;
  assign #1 w1 = a;
  assign #(1, 2) w2 = a;
  assign #(1, 2, 3) w3 = a;
endmodule
