
module m;
    wire [3:0] v, u;
    wire a, b, c;
    wire w[2];

    rtran g1(v, u);
    rtranif1 g2(v[1:0], u[3:2], c);
    rtranif0 g3(a, {b}, c);

    rtran g4(a, b);
    rtranif1 g5(v[0], u[1], c);
    rtranif0 g6(w[0], a, c);
    rtran g7[3:0](v, u);
    tran g8(v, u);
endmodule
