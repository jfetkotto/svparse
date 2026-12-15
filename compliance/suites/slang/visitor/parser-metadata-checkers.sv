
checker myChecker(logic a, event clk);
    assert property (@clk a);
endchecker

module m(input logic clk, a);
    always @(posedge clk) begin
        procChecker c(a, posedge clk);
    end
endmodule
