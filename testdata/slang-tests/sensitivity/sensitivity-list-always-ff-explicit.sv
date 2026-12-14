
module m(input logic clk);
    logic [7:0] count;
    always_ff @(posedge clk) begin
        count <= count + 1;
    end
endmodule
