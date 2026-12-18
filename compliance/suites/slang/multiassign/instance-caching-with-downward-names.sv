
module m;
    logic i;
    assign i = 0;
endmodule

module top;
    assign m2.i = 1;
    m m1(), m2();
endmodule
