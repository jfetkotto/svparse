
module m;
    logic clk, a;
    assert property (@(posedge clk) a) assert (a); else assert (!a);
    always @(posedge clk) assert property (a) assert (a);
    cover property (@(posedge clk) a) begin assert (a); end
endmodule
