
module m;
    logic [2:0] v;
    int i;
    logic [3:0] r;

    initial begin
        r = v << 4;     // warn: shift by 4 == width (4 bits)
        r = v << 5;     // warn: shift by 5 > width
        r = v >> 4;     // warn: shift by 4 == width
    end
endmodule
