
typedef enum { A, B } foo;
module m(output int i);
endmodule

module top;
    foo i;
    m m1(i);
endmodule
