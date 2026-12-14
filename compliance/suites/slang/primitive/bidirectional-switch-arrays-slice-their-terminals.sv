
module m;
    wire [3:0] v, u;
    wire [7:0] x;
    wire a, c;

    rtran g1[3:0](v, u);
    rtranif1 g2[1:0](v[1:0], u[3:2], c);
    rtran g3[3:0](a, u);
    tran g4[3:0](x, u);
    rtran g5[3:0](v + 1, u);
endmodule
