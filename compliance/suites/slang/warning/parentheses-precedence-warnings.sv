
module m;
    int unsigned flags;
    logic a, b, c;
    int unsigned d, e;
    logic [3:0] f;
    initial begin
        if (flags & 'h1 == 'h1) begin end
        if (a & b | c) begin end
        if (a | b ^ c) begin end
        if (a || b && c) begin end
        if ((f << 1 + 1) == 2) begin end
        if (!d < e) begin end
        if (!d & e) begin end
        if ((a + b ? 1 : 2) == 2) begin end
        if (a < b < c) begin end
        c |= a & b;
        if (!a inside {0, 1, 0}) begin end
    end
endmodule
