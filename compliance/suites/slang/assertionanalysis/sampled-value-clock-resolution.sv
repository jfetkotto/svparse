
module m;
    logic a;
    assert property (disable iff ($past(a)) @($rose(a)) a);

    logic clk, clk2;
    logic x, y = $rose(x);
    always @(posedge clk) begin
        @(negedge clk2);
        x = $past(y, 5);
    end

    always @($fell(x)) begin end

    wire z;
    assign z = $past(x, 5);
endmodule

module n;
    logic clk, clk2;
    default clocking @clk; endclocking

    logic x, y = $rose(x);
    always @(posedge clk) begin
        @(negedge clk2);
        x = $past(y, 5);
    end

    always @($fell(x)) begin end

    wire z;
    assign z = $past(x, 5);
endmodule
