
module m(a, b);
    output a;
    input b;

    int i = 1;
    typedef int foo_t;

    localparam int j = 2;
    foo_t a = j;

    nettype int nt;
    nt #3 b;
endmodule
