
module m;
    logic a, b, clk;
    event e1, e2;
    always_ff @(posedge clk) begin a <= b; wait (b); end
    always_ff @(posedge clk) begin a <= b; wait_order (e1, e2); end
    always_ff @(posedge clk) begin a <= b; expect (@(posedge clk) b); end
    always_ff @(posedge clk) begin a <= b; if (b) ->e1; end
    always @(posedge clk) begin a <= b; wait (b); end
endmodule
