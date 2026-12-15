
interface J;
    enum enum { Z } [1:0] { C, D } [2:0] c;
    modport m(output .S(c));
endinterface

module n(J.m j);
    assign j.S = 0;
endmodule

module top;
    J j1(), j2();
    n n1(j1), n2(j2);
endmodule
