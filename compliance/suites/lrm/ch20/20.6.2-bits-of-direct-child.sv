// lrm: 20.6.2 23.6 23.10
// expect: pass
module sized_child #(parameter int W = 2) (input logic [W-1:0] data);
endmodule
module top(input logic [4:0] runtime_value);
  localparam int W = $bits(u.data);
  sized_child #(5) u(runtime_value);
  if (W != 5) $error("$bits of a child port uses the instance width");
endmodule
