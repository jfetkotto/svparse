
module m(q, p);
    output int q = $bits(enum { X = $bits(p) }), p;
endmodule
