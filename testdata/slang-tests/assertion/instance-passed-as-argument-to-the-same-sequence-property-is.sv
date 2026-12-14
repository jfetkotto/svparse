
module top(input logic clk, a, b, c, output logic y);
    sequence s(x, y);
        x ##1 y;
    endsequence

    property p1(x, property q);
        x |=> q;
    endproperty

    property p2(x, property q);
        x |-> q;
    endproperty

    property pq(x, property q);
        q and nexttime pq(x, q);
    endproperty

    property pa(property q);
        q and nexttime pb(q);
    endproperty

    property pb(property q);
        q and nexttime pa(q);
    endproperty

    let l(x) = x + 1;
    assign y = l(l(a));

    c1: cover property (@(posedge clk) s(a, s(b, c).triggered));
    a1: assert property (@(posedge clk) p2(a, p2(b, c)));
    a2: assert property (@(posedge clk) not p1(a, p1(b, c)));
    a3: assert property (@(posedge clk) pq(a, pq(b, c)));
    a4: assert property (@(posedge clk) pa(pb(pa(c))));
endmodule
