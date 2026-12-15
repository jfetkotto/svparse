
module m;
    enum { A = int'(B) + 1, B = 1, C = D, D = D } e;
    localparam int p = A;
endmodule
