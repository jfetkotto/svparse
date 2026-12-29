// lrm: 12.7.1 10.7 6.5
// expect: pass
// As a signed byte 200 is -56, and i goes from there to -55.
module top;
  logic [3:0] e;
  assign e[2] = 1;
  initial
    for (byte i = 200; i < -54; i++) e[i + 56] = 0;
endmodule
