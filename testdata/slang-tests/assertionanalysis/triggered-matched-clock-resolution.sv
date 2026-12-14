
module n(input logic a);
endmodule

module m;
    sequence s;
        1;
    endsequence

    initial begin
        wait (s.triggered);
    end

    always @(s) begin end

    wire w = s.triggered;

    n n1(.a(s.triggered));

    clocking cb @(s); endclocking

    logic clk1, clk2;
    sequence s2;
        @(posedge clk2) 1 ##1 @(posedge clk1) 1;
    endsequence

    sequence s3;
        @(posedge clk1) 1 ##1 @(posedge clk2) 1;
    endsequence

    assert property (disable iff (s.triggered) @s @(posedge clk1) s2.triggered || s3.triggered);
    assert property (s.triggered || s.matched);
    assert property (s.triggered);
    assert property (s2.triggered);
endmodule
