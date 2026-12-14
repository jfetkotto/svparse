
module m;
    logic [7:0] v;
    logic [7:0] r;
    int i;

    initial begin
        r = v << i;     // ok: non-constant shift amount
        r = v << 0;     // ok: zero is valid
    end
    if (0) begin
        assign r = v << -1;  // ok: unevaluated branch
    end
endmodule
