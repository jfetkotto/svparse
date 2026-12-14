
module m #(parameter type enum foo, type class c)();
endmodule

class C;
endclass

module top;
    typedef struct { logic l; } asdf_t;
    m #(.foo(enum { A, B }), .c(C)) m1();
    m #(.foo(int), .c(asdf_t)) m2();
endmodule
