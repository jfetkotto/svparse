
interface I;
    int i;
    modport m(output i);
endinterface

module m(I.m i);
    assign i.i = 1;
endmodule

interface J;
    logic [3:0] a;
    logic [2:0] b;
    modport m(output .R(b[1:0]));
endinterface

module n(J.m j);
    assign j.R[1:0] = 2;
endmodule

module top;
    I i();
    m m1(i), m2(i);

    J j1(), j2();
    n n1(j1), n2(j2);

    assign j2.b[1] = 1;
endmodule
