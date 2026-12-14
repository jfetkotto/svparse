
module m;
    int r;
    int v;

    initial begin
        r = 10 / 1;         // ok: divisor is not zero
        r = 10 / v;         // ok: divisor is not a compile-time constant
    end
    if (0) begin
        assign r = 10 / 0;  // ok: unevaluated branch
    end
endmodule
