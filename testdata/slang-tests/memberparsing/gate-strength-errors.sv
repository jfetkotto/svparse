
module m;
    pullup (supply0, highz1) a(foo);
    pullup (highz1) b(foo);
    pullup (strong0) c(foo);
    pullup (strong1) d(foo);
    cmos (supply0, highz1) e(foo);
    tran #1 f(foo);
    and #(1,2,3) g(foo, 1, 1);
endmodule
