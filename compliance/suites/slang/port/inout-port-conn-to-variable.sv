
module m(logic a);
endmodule

module top;
    logic a;
    m m1(a);
    m m2(.a);
endmodule
