
module m(a[1:0]);
    ref int a;
endmodule

module n(ref int a);
endmodule

module top;
    m m1();
    n n1();
endmodule
