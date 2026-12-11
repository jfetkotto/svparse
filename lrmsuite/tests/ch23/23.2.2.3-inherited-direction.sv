// lrm: 23.2.2.3
// expect: pass
// A port with no direction takes the previous port's direction.
module m (input a, b, output c, d);
  assign c = a;
  assign d = b;
endmodule
