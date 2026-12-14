
module top;
    logic clk, a, b;
    global clocking @(posedge clk); endclocking
    a1: assert property (@(posedge clk) disable iff ($future_gclk(a)) b);
    a2: assert property (@(posedge clk) disable iff (a || $rising_gclk(b)) b);

    // Legal.
    b1: assert property (@(posedge clk) disable iff ($past_gclk(a)) b);
    b2: assert property (@(posedge clk) disable iff (a) $future_gclk(b));
endmodule
