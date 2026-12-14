
module m;
    logic [7:0] a;
    logic b;
    logic clk;

    sequence s1;
        int v = 1, w = $bits(enum { A = $bits(v) });
        logic [int'(A) - 1:0] u;
        (a == 8'd32, v = int'(A) + w);
    endsequence

    sequence s2(x);
        int v = $bits(enum { B = $bits(x) });
        enum { C, D } e;
        (a == $bits(enum { E = $bits(v) }), e = D, v = int'(E) + int'(B));
    endsequence

    property p1(x);
        int v = $bits(enum { F = $bits(x) });
        @(posedge clk) (b, v = int'(F)) |-> a == $bits(enum { G = $bits(v) + $bits(x) });
    endproperty

    assert property (@(posedge clk) s1);
    assert property (@(posedge clk) s2(a));
    assert property (@(posedge clk) s2(b));
    assert property (p1(a));
    assert property (p1(b));
endmodule
