
module m;
    logic clk;
    event a;
    default clocking @clk; endclocking
    initial begin
        ->> ##3 a;
    end

    logic b;
    assert property (@* b ##1 @(*) b);
endmodule
