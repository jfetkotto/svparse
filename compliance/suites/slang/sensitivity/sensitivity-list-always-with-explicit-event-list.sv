
module m;
    logic a, b, y;
    always @(a or b) begin
        y = a & b;
    end
endmodule
