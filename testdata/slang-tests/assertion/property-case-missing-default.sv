
module m(input clk, input logic [3:0] a);
    assert property (@(posedge clk) case (a) 1: 1; endcase);
    assert property (@(posedge clk) case (a) 1: 1; default: clk; endcase);
endmodule
