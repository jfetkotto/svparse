
module m;
    int foo;
    module n;
        assign foo = 1;
    endmodule
endmodule

module top;
    m m1();
    m m2();
endmodule
