
nettype real rnet;
typedef int ia_t[2];
nettype ia_t anet;
typedef struct { int a; } s_t;
nettype s_t snet;
nettype logic [3:0] vnet;

module drv(output real o);
    assign o = 1.0;
endmodule

module m;
    rnet r [2][3];
    anet a [2];
    anet b;
    snet s [2];
    vnet v [2];

    assign r[0][1] = 1.0;
    drv d(r[1][2]);
    assign a[0] = '{1, 2};
    assign s[1] = '{a: 1};
    assign v[1] = 4'd1;

    assign a[1][0] = 1;
    assign b[0] = 1;
    assign s[0].a = 1;
    assign v[0][1] = 1;
endmodule
