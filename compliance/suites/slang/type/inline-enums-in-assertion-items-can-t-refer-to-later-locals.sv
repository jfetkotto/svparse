
module m;
    logic clk;
    sequence s;
        int v = $bits(enum { A = $bits(w) }), w = 1;
        1;
    endsequence
    assert property (@(posedge clk) s);
endmodule
