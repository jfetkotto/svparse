
module m(input logic clk);
    logic a, r;
    logic [7:0] x, y;
    always @(posedge clk) begin
        r <= $rose(a,);
        r <= $fell(a,);
        r <= $stable(a,);
        r <= $changed(a,);
        x <= $past(y,,,);
        x <= $past(y,2,,);
    end

    assert property (@(posedge clk) $rose(a,) |-> $past(y,,,) == 0);
endmodule
