// lrm: 16.12.17
// expect: pass
module m (input logic clk, a, b);
  property p; a and (1'b1 |=> p); endproperty
  property q(x); x or (1'b1 |=> q(x)); endproperty
  property until_b; b or (a and nexttime until_b); endproperty
endmodule
