
module r({a, b});
    ref logic a;
    output logic b;
    assign a = 1;
endmodule

module v(ref .a(foo.b));
    struct { logic a; logic b; } foo;
    assign foo.b = 1;
endmodule

module w(ref .a(foo[0][1]));
    logic [1:0] foo[2][3];
    assign foo[0][1][0] = 1;
    assign foo[0][1][1] = 1;

    assign foo[1][0] = 1;
    assign foo[1][0][1] = 1;
endmodule

module x(ref .a(foo), .b(foo));
    logic foo;
    assign foo = 1;
endmodule

module y(ref .a(foo[0]));
    logic [5:3] foo[2];
    assign foo[0][5] = 1;
endmodule

module top;
    logic [1:0] q;
    r r1(q);
    assign q[1] = 1;

    logic s [1:0][3:1];
    v v1(s[1][1]);
    assign s[1][1] = 1;

    logic [1:0] t [1:0][3:1];
    w w1(t[1][1]);
    assign t[1][1][0] = 1;

    logic u, v;
    x x1(u, v);
    assign {u, v} = 1;

    logic [2:4] z;
    y y1(z);
    assign z[2:3] = 1;
endmodule
