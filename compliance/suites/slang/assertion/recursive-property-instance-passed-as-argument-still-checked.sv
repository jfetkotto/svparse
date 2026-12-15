
module top(input logic clk, a, b);
    property prop_always(p);
        p and (1'b1 |=> prop_always(p));
    endproperty

    property p1(x, property q);
        x |=> q;
    endproperty

    property r(property q);
        q;
    endproperty

    property pv(x);
        r(x and pv(x));
    endproperty

    sequence t(y);
        y;
    endsequence

    sequence sv(x);
        t(sv(x));
    endsequence

    a1: assert property (@(posedge clk) not p1(a, prop_always(b)));
    a2: assert property (@(posedge clk) pv(a));
    c1: cover property (@(posedge clk) sv(a));
endmodule
