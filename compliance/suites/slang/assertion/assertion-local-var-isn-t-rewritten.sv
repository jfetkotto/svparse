
sequence s(local int a);
    (1, a++) ##1 1;
endsequence

module m(input clk);
    assert property (@(posedge clk) s(1));
endmodule
