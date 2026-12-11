// lrm: 6.20.7 16.9.2
// expect: pass
// "$" is the unbounded value; a parameter can hold it and a range can use it.
module m (input logic clk, a, b);
  parameter int UNB = $;
  property p; @(posedge clk) a |-> ##[1:UNB] b; endproperty
  assert property (p);
  property q; @(posedge clk) a |-> ##[1:$] b; endproperty
  assert property (q);
endmodule
