
module m;
    logic a, y;
    always @(*) begin
        static logic temp;
        temp = a;       // reads 'a' (external), writes 'temp' (local)
        y = temp;       // reads 'temp' (local, must be excluded)
    end
endmodule
