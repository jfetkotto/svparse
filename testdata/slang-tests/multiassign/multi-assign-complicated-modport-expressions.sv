
class C;
    int i;
endclass

interface I;
    logic [1:0] b, d;
    logic [2:3] c, e;
    C g;

    typedef struct { logic [1:0] q; logic [1:0] r; } S;

    modport m(output .a({b, c}), .d(S'{d, e}), .f(g), ref .h(g));
endinterface

module n(I.m im);
    C c = new;
    assign im.a[2] = 1;
    assign im.d.r[0] = 1;
    always_comb im.f = c;
    always_comb im.h = c;
endmodule

module top;
    I i();
    n n1(i);

    assign i.b[0] = 1;
    assign i.d = 1;
endmodule
