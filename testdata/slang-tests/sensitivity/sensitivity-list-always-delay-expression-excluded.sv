
module m;
    logic a, b, y;
    logic [7:0] dly;
    always @(*) begin
        y = a;
        #dly
        y = b;
    end
endmodule
