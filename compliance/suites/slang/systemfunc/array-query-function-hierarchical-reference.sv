
module m;
    localparam int p1 = $left(n.foo);
    localparam int p2 = $dimensions(n.foo);
endmodule

module n;
    int foo[3];
endmodule
