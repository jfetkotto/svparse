
module a(input enum { A1, A2 } p, input int w = 4,
         input logic [$bits(enum { A3 = $bits(w) })-1:0] q,
         input int r = $bits(enum { A4 = $bits(p) }));
    enum { A5 = $bits(w) } e;
    if (int'(A3) != 32) $error("A3");
    if (int'(A5) != 32) $error("A5");
    if ($bits(q) != 32) $error("q");
endmodule

module b(p, q, r);
    parameter int W = 8;
    input enum { B1, B2 } p;
    enum { B3 = W } e;
    input int q;
    output int r = $bits(enum { B4 = $bits(q) + B3 });
    if (int'(B4) != 40) $error("B4");
endmodule

interface i;
    logic x;
endinterface

module c(i a, i b[$bits(enum { C1 })]);
endmodule

module d(a, b);
    i a;
    i b[$bits(enum { D1 })];
endmodule

nettype logic [3:0] nt;
module f;
    nt n1, n2 = $bits(enum { F1 = $bits(n1) });
    if (int'(F1) != 4) $error("F1");
endmodule

typedef int myint;
module g;
    myint a = 1, b = $bits(enum { G1 = $bits(a) });
    myint c = $bits(enum { G2 }), d = G2;
    if (int'(G1) != 32) $error("G1");
endmodule

module h;
    int a = 1, b = $bits(enum { H1 = $bits(a) });
    wire [3:0] w, v = $bits(enum { H2 = $bits(w) });
    if (int'(H1) != 32) $error("H1");
    if (int'(H2) != 4) $error("H2");
endmodule

module j;
    typedef struct packed {
        logic [2:0] a;
        logic [$bits(enum { J1 = $bits(a) }):0] b, c;
        enum logic { J2 } d, e;
    } s1;

    typedef union packed {
        logic [3:0] a;
        logic [$bits(enum { J3 = $bits(a) })-29:0] b;
    } u1;

    typedef struct {
        int a, b[$bits(enum { J4 = $bits(a) })];
        enum { J5, J6 } c, d;
    } s2;

    typedef union {
        int a, b[$bits(enum { J7 = $bits(a) })];
        enum { J8 } c;
    } u2;

    s1 w;
    u1 x;
    s2 y;
    u2 z;
endmodule

module l;
    int a[3];
    int y;
    initial begin
        foreach (a[i]) y = $bits(enum { L1 = $bits(i) });
        lbl: foreach (a[i]) y = $bits(enum { L2 = $bits(i) }) + L2;
        y = $bits(enum { L0 });
        y = L0;
        if (y) begin
            y = $bits(enum { L01 });
            for (int i = 0; i < 1; i++) y = L01;
        end
        if ($bits(enum { L3 })) for (int i = 0; i < 1; i++) y = L3 + $bits(enum { L4 = $bits(i) });
        for (y = $bits(enum { L5 }); y < 1; y++) y = L5;
        for (int i = 0, j = $bits(enum { L6 = $bits(i) }); i < $bits(enum { L7 = $bits(j) });
             i += $bits(enum { L8 }))
            y = L6 + L7 + L8;
    end
endmodule

checker ck;
    rand int x;
    rand int y = $bits(enum { M1 = $bits(x) });
endchecker

class k1;
    int x;
    int y = $bits(enum { K1 = $bits(x) });
    enum { K2 = $bits(x) } e;
endclass

module m;
    task automatic t;
        input int a;
        input int b[$bits(enum { N1 = $bits(a) })];
    endtask
endmodule

module top;
    i ifa();
    i ifb[32]();
    logic [31:0] v1;
    int v3, v4;

    a a1(.p(), .w(), .q(v1), .r());
    b b1(.p(), .q(v3), .r(v4));
    c c1(ifa, ifb);
    d d1(ifa, ifb);
    f f1();
    g g1();
    h h1();
    j j1();
    l l1();
    ck ck1();
    m m1();
    k1 k;
endmodule
