
module m;
    localparam int foo = 3;
    enum { A[foo:1], B[foo], C[foo+:2] } asdf;
endmodule
