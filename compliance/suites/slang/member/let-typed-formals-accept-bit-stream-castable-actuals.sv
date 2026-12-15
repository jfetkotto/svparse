
module m;
    typedef struct { int a; } us_t;
    typedef struct { int a; int b; } big_t;
    let fi(int x) = x;
    let fus(us_t x) = x.a;
    let fb(big_t x) = x.a;

    localparam us_t u = '{a: 7};
    localparam int a1 = fi(u);
    localparam int a2 = fus(5);
    int q[$];
    int a3;
    int a4 = fb(5);
    initial a3 = fi(q);
endmodule
