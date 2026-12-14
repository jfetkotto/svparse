
module test(
    input logic A,
    input logic B,
    input logic clk
);
    assert property (@(posedge clk) A |=> ##[C] B);
endmodule
