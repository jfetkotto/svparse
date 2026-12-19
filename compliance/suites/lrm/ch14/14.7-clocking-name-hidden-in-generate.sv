// lrm: 14.7 23.9
// expect: pass
// A variable of a generate block named like the module's clocking block
// hides it inside the block.
module m (input logic clk, input logic a);
  typedef struct { logic x; } s_t;
  clocking cb @(posedge clk); input a; endclocking
  logic r;
  if (1) begin : g
    s_t cb;
    initial cb.x = 1'b1;
    assign r = cb.x;
  end
  initial $display(cb.a);
endmodule
