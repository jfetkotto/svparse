
module top;
    logic clk, a, b;
    default clocking @(posedge clk); endclocking

    a1: assert property (@(posedge clk) accept_on($rose(a)) b);
    a2: assert property (sync_reject_on($past(a)) b);
    a3: assert property (@(posedge clk) reject_on($fell(a, @(posedge clk))) b);
    a4: assert property (@(posedge clk) sync_accept_on($sampled(a)) b);
    a5: assert property (@(posedge clk) $rose(a) |-> b);
endmodule
