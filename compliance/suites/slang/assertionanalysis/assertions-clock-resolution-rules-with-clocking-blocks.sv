
module m(input a, b, clk, clk2, clk3);
    clocking primary_clk @(posedge clk);
        property p3; not (a ##2 b); endproperty
    endclocking

    assert property (primary_clk.p3);

    property p2;
        @(posedge clk2) a and @(posedge clk3) b;
    endproperty

    clocking cb1 @(posedge clk);
        property p1; not p2; endproperty
    endclocking

    assert property (cb1.p1);

    clocking cb2 @(posedge clk2);
        property p1; not primary_clk.p3; endproperty
    endclocking

    assert property (cb2.p1);
endmodule
