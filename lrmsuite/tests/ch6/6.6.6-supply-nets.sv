// lrm: 6.6.6
// expect: pass
module m;
  supply0 gnd;
  supply1 vcc;
  wire w = gnd | vcc;
endmodule
