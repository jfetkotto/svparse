// lrm: 10.3 10.3.1 10.3.2 10.3.3
// expect: pass
module m;
  logic a, b;
  wire w1, w2, w3, w4;
  wire [3:0] v;
  logic lv;
  assign w1 = a;
  assign w2 = a, w3 = b;
  assign #5 w4 = a;
  assign v[1:0] = 2'b01;
  assign v[3:2] = 2'b10;
  assign {w1, w2} = 2'b00;
  assign (strong0, weak1) w3 = a;
  assign lv = a;
endmodule
