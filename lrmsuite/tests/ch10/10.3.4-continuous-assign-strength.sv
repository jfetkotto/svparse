// lrm: 10.3.4
// expect: pass
module m;
  wire w;
  logic a, b;
  assign (strong1, weak0) w = a;
  assign (pull1, pull0) w = b;
endmodule
