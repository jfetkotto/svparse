
module m #(type t);
    struct { t bar; } foo;
endmodule

module n;
    m #(int) m1();
    m #(real) m2();
    initial m1.foo = m2.foo;
endmodule
