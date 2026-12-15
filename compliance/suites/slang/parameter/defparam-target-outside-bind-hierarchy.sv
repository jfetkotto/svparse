
module m;
    defparam n1.p = 2;
endmodule

module n;
    parameter p = 1;
endmodule

module top;
    bind top m m1();
    n n1();
endmodule
