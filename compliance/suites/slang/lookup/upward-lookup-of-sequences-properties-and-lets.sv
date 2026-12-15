
module c;
    logic clk, x;
    int r;
    initial r = plet(1);
    assert property (@(posedge clk) pseq(x));
    assert property (@(posedge clk) pprop(x));
    initial r = pf(1);
    assert property (@(posedge clk) pseq2);
endmodule

module b;
    let plet(a) = a + 1;
    sequence pseq(a); a ##1 a; endsequence
    property pprop(a); a |=> a; endproperty
    function int pf(int a); return a; endfunction
    logic y;
    sequence pseq2; y ##1 y; endsequence
    c c1();
endmodule

module top;
    b b1();
endmodule
