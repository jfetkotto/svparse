// lrm: 16.10
// expect: pass
module m (input logic clk, valid, input logic [7:0] data, out);
  sequence s;
    logic [7:0] v;
    (valid, v = data) ##1 (out == v);
  endsequence
  property p;
    logic [7:0] v;
    @(posedge clk) (valid, v = data) |-> ##2 (out == v);
  endproperty
  assert property (p);
endmodule
