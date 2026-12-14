
module m;
    typedef struct { int a; } us_t;
    typedef int ua_t[2];
    let fus(us_t x) = x.a;
    let fa(ua_t x) = x[0];
    localparam int a1 = fus(1.5);
    localparam int a2 = fa(5);
endmodule
