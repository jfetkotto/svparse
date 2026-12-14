
module m (a,a);
    input a;
endmodule

module n ({a, b}, a);
    input a;
    output b;
endmodule

module o (.a(i), .b(i), .c());
    inout i;
endmodule

module p (.a({b,c}), f, .g(h[1]), .i(foo[3:1]));
    input b,c,f,h[2];
    input logic [7:0] foo;
endmodule

module top;
    wire a;
    wire [1:0] b;

    m m1(a, a);
    n n1(b, 1);
    o o1(a, a, );
    o o2(.a, .b(a), .c());
    p p1(.a(b), .f(1), .g(b[0]), .i(3'd3));
endmodule
