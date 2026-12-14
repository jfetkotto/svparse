// lrm: 27.4
// expect: pass
module m (input logic clk);
  logic [3:0] q;
  for (genvar i = 0; i < 4; i++) begin : g
    always_ff @(posedge clk) q[i] <= ~q[i];
  end
endmodule
