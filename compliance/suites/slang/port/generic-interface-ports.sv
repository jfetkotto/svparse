
interface I;
    int i;
    int j;
    modport m(input i);
    modport n(input j);
endinterface

interface J;
    int k;
endinterface

module m (interface a, b, interface.m c, d, e, interface.n f);
    initial $display(a.i, a.j);
    initial $display(b.i, b.j);
endmodule

module n;
    I i();
    J j();

    m m1(i, i.m, j, i, i.m, i.m);
endmodule
