
module m(input clk, a, b);
    property p(x); @(posedge clk) a ##[x:2] b; endproperty
    sequence s(x); a [*x:2] ##1 b; endsequence

    assert property (p(1));
    assert property (@(posedge clk) s(2));
    assert property (p(3));
    assert property (@(posedge clk) a ##[$:2] b);
endmodule
