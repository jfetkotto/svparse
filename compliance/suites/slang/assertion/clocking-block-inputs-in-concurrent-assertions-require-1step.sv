
module top;
    logic clk, x, y, z;
    clocking cb1 @(posedge clk); input #1step x; input y; endclocking
    clocking cb2 @(posedge clk); default input #1step; input x; endclocking
    clocking cb3 @(posedge clk); input #0 x; input #2 y; input negedge z; endclocking
    clocking cb4 @(posedge clk); default input #3; input x; input #1step y; endclocking

    // Legal: explicit or default #1step skew.
    a1: assert property (@(posedge clk) cb1.x && cb1.y);
    a2: assert property (@(posedge clk) cb2.x);
    a3: assert property (@(posedge clk) cb4.y);

    // Illegal.
    b1: assert property (@(posedge clk) cb3.x);
    b2: assert property (@(posedge clk) cb3.y);
    b3: assert property (@(posedge clk) cb3.z);
    b4: assert property (@(posedge clk) cb4.x);
    b5: assert property (@(posedge clk) $rose(cb3.x));

    // Sampled value functions in procedural code use the sampled value too.
    always @(posedge clk) if ($fell(cb4.x)) begin end

    // Plain procedural references aren't restricted.
    always @(posedge clk) if (cb3.x) begin end
endmodule
