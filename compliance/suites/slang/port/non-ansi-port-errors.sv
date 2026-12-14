
interface I;
    int foo;
    modport mod(input foo);
endinterface

module m;
    I i2(), i3 [2] ();
    n n1(i1, i2, i3);
endmodule

module n(x, y, z);
    I.mod y;
    I y;
    I z[2];
    I z;
endmodule

module o(x);
    I x[foo];
endmodule

module p(x, {y, z, w});
    const ref int x;
    I y;
    I.mod z;
endmodule

module q({x, y}, {z, w}, {q, r});
    input foo x;
    input y, z, w[3];

    input [16777215-1:0] q, r;
endmodule

module r({x, y}, {z, w}, {q, r}, {o, p});
    inout x;
    output logic y;

    input logic z;
    inout w;

    ref int q;
    output r;

    input o;
    ref int p;
endmodule

module s(x, y, z, w, q, r[2]);
    input x = 1;
    output int y = foo;
    I z = 3;
    I.mod w = 3;

    int baz;
    output int q = baz;

    I r;
endmodule
