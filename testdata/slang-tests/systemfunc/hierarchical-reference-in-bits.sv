
module m;
    localparam int k = $bits(n.foo);
endmodule

module n;
    int foo;
endmodule
