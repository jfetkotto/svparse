
module m;
    logic clk, a, b;
    property r1; a ##1 b |-> r1; endproperty
    property r2; a ##[1:3] b #-# r2; endproperty
    property r3; a |-> r3; endproperty
    property r4; a ##[0:1] b |-> r4; endproperty
    property r5; a[*0:1] ##1 b |-> r5; endproperty
    property r6; a[*2] |-> r6; endproperty

    assert property (@(posedge clk) r1);
    assert property (@(posedge clk) r2);
    assert property (@(posedge clk) r3);
    assert property (@(posedge clk) r4);
    assert property (@(posedge clk) r5);
    assert property (@(posedge clk) r6);
endmodule
