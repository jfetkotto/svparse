
module m;
    assign $root.top.n1.l = 1;
endmodule

module n;
    logic l;
endmodule

module top;
    n n1();
    m m1(), m2();
endmodule
