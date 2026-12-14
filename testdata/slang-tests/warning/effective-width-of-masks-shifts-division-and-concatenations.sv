
module m;
    logic [7:0] x;
    logic [3:0] a;
    logic signed [7:0] sx;
    int i;
    logic [3:0] y1, y2, y3, y4, y5, y6, y7, y8, y9, y10, y11;
    logic [7:0] z1;

    // None of these truncate.
    assign y1 = x & 8'h0F;
    assign y2 = x >> 4;
    assign y3 = x % 10;
    assign z1 = {8'h00, x};
    assign y4 = sx & 8'sh0F;
    assign y5 = {4'b0, x[3:0]};
    assign y6 = i[7:0] & 4'hF;
    assign y7 = x[7:4] / x;

    // These do.
    assign y8 = x & -1;
    assign y9 = x / 2;
    assign y10 = x >> 3;
    assign y11 = {1'b1, a};
endmodule
