
module m(input clk);
    sequence s1; 1; endsequence
    property p1; 1; endproperty
    let l1 = 1;

    sequence s2; 1; endsequence
    property p2; 1; endproperty
    let l2 = 1;

    assert property (@(posedge clk) s2);
    assert property (@(posedge clk) p2);
    (* unused *) int i = l2();
endmodule
