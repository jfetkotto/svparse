// lrm: 23.5 23.3.2
// expect: pass
extern module m(a, , b);
module m(.*);
  input a;
  output b;
  assign b = a;
endmodule
module top;
  wire x, y, z;
  m u(x, , y);
  m w(.a(x), .b(z));
endmodule
