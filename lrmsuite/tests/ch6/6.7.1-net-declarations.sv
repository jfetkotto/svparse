// lrm: 6.7.1 6.9.1
// expect: pass
module m;
  logic a;
  wire w1 = a;
  wire #5 w2;
  wire #(1, 2, 3) w3;
  wire signed [7:0] w4;
  wire logic [7:0] w5;
  wire (strong0, weak1) #2 w6 = a;
  wire w7 = a, w8 = a;
  wire scalared [3:0] w9;
  wire vectored [3:0] w10;
  tri0 [3:0] #(1) w11;
endmodule
