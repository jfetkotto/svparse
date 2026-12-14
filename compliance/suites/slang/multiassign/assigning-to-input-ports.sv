
module m(input .a(a), input int b, output int c);
    int a;
    assign a = 1;
    assign b = 2;
endmodule

module n(a[1:0]);
    input var [3:0] a;
    assign a[2:1] = 1;
    assign a[3] = 1;
endmodule

module o;
    int a, b, c = 1;
    m m1(.a, .b, .c);
endmodule
