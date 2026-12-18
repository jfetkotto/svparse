
module m;
    localparam string p = $typename(n.foo);
endmodule

module n;
    int foo;
endmodule
