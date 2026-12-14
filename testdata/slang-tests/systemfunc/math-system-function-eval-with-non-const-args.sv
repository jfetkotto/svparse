
module m;
    int iv;
    int bv;
    real r;
    localparam int a = $countbits(iv, 0);
    localparam int b = $countbits(4, bv);
    localparam real c = $ln(r);
    localparam real d = $pow(r, 2.0);
endmodule
