
localparam int A = 1;
module m(input int a = C, enum {C,D} c);
    localparam int q = A + $bits(enum{A=4,B});
    localparam int r = A;
endmodule
