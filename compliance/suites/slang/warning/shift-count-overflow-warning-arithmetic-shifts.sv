
module m;
    int v;          // signed 32-bit
    int r;

    initial begin
        r = v >>> 32;   // warn: shift by 32 == width
        r = v >>> 31;   // ok: shift by 31 < width
        r = v <<< 32;   // warn: shift by 32 == width
    end
endmodule
