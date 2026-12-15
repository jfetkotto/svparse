
interface I;
    int i;
    modport m(output i);
endinterface

interface J(I.m m);
    modport n(output .q(m.i));
endinterface

module m(J.n n);
    assign n.q = 1;
endmodule

module top;
    I i1();
    J j1(i1);
    m m1(j1);
    m m2(j1);
endmodule
