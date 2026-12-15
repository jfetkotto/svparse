
module m;
    localparam p = $isunbounded(n.foo);
endmodule

module n;
    int foo;
endmodule
