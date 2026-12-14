
module m(input .a(), .b(foo[3:2]), .c(3'd3), output .d(3'd3), ref .e(bar), i);
    logic [4:0] foo;
    const int bar = 2;
endmodule

module top;
    logic [2:0] foo;
    int bar;
    logic i;
    m m1(.a(1), .b(2'd2), .c(), .d(foo), .e(bar), .i);
endmodule
