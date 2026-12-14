
module a(input int p = $bits(enum { A1 = $bits(q) }), input int q);
endmodule

module b;
    int x = $bits(enum { B1 = $bits(y) }), y;
    int z = C1, w = $bits(enum { C1 });
endmodule

module top;
    a a1(.q(1));
    b b1();
endmodule
