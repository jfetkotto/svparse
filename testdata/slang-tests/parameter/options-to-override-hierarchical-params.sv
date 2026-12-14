
package p;
    typedef enum { A = 8, B = 9 } et;
endpackage

module n;
    m m1();
    m #(3, "asdf", 1.6, p::A) m2();
endmodule

module m #(parameter int foo, string bar, real baz, p::et e);
    localparam int j = foo + int'(bar == "asdf" ? baz : 0) + int'(e);
endmodule
