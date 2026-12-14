
module m;
    logic [2:0] v;
    int i;
    logic [3:0] r;

    initial begin
        r = v << 3;     // ok: shift by 3 < width
        r = v << i;     // ok: non-constant shift amount
        r = v >> 0;     // ok: shift by 0
    end
    if (0) begin
        assign r = v << 4;  // ok: unevaluated branch
    end
endmodule
