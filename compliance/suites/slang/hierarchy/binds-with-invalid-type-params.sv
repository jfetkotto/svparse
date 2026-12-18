
typedef enum { A, B } baz;

module m;
    typedef struct { real r; } asdf;
    typedef struct { int a; } bar;
endmodule

module n #(parameter type t, parameter type u, parameter type v);
endmodule

module top;
    m m1();

    typedef struct { int a; } asdf;
    bind top.m1 n #(asdf, bar, baz) n1();
endmodule
