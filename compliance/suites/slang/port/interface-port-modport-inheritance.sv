
interface I;
    int i;
    int j;
    modport m(input i);
endinterface

module m (I.m a, b);
    initial $display(a.i, a.j);
    initial $display(b.i, b.j);
endmodule

module n;
    I a();
    m m1(a, a);
endmodule
