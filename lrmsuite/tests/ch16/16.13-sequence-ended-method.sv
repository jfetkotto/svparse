// lrm: 16.13.5 16.13.6
// expect: pass
module m (input logic clk, a, b);
  sequence s; @(posedge clk) a ##1 b; endsequence
  sequence t; s.triggered; endsequence
  property p; @(posedge clk) s.triggered |-> a; endproperty
  property q; @(posedge clk) s.matched |-> a; endproperty
  initial wait (s.triggered);
endmodule
