
module top;
    logic clk, a, b;
    default clocking @(posedge clk); endclocking

    sequence r1(s); s ##1 b; endsequence
    sequence r2(sequence s); s ##1 b; endsequence
    sequence r3(s = a[*0]); s ##1 b; endsequence
    sequence r4(s); s; endsequence
    property p1(s); s |=> b; endproperty
    property p2(s); s |-> b; endproperty
    property p3(property q); b |-> q; endproperty
    sequence inner(t); t; endsequence
    sequence r5(s); inner(s); endsequence

    assert property (r1(a[*0]));
    assert property (r1(a[*0:1]));
    assert property (r2(a[*0]));
    assert property (r3());
    assert property (p1(a[*0]));

    assert property (r4(a[*0]));
    assert property (p2(a[*0]));
    assert property (p3(a[*0]));
    assert property (r5(a[*0]));
endmodule
