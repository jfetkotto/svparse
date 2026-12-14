
module m;
    logic [3:0] a, b;
    covergroup cg;
        cross a, b[$bits(enum logic [1:0] { X1 = 1 }):0] iff ($bits(enum { X2 = 1 }) > 0);
    endgroup
endmodule
