
struct { int a; } genblk1;

module m;
    if (1) begin end

    int b;
    always_comb b = genblk1.a;
endmodule
