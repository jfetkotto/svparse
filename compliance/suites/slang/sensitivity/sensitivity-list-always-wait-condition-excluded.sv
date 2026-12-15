
module m;
    logic done, a, b, y;
    always @(*) begin
        y = a;
        wait (done)
            y = b;
    end
endmodule
