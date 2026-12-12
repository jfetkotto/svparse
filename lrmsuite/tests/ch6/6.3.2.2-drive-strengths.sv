// lrm: 6.3.2.2 28.11
// expect: pass
// A drive strength pair names one strength for 0 and one for 1, in either order.
module m;
  logic a, b;
  wire (strong0, strong1) w1 = a;
  wire (pull1, weak0) w2 = b;
  wire (supply0, highz1) w3 = a;
  wire (highz0, supply1) w4 = b;
  assign (strong1, weak0) w1 = b;
endmodule
