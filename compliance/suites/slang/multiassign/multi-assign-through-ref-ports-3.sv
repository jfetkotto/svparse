
module y(ref .a(foo));
    logic [5:3] foo;
    assign foo[3] = 1;
endmodule

module b(ref logic[7:0] a [2:6]);
    assign a[3][5:4] = 1;
endmodule

typedef struct { logic a[2:8]; } bar_t;
module c(ref bar_t a);
    assign a.a[4:5] = '{1, 0};
endmodule

module top;
    logic [2:4] z;
    y y1(z);
    assign z[4] = 1;

    struct packed { logic a; logic b; } [1:4] a [5:1];
    b b1(a);
    assign a[4][2].b = 1;

    bar_t d;
    c c1(d);
    assign d.a[4:5] = '{0, 1};
endmodule
