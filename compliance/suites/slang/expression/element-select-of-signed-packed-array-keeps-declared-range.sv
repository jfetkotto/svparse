
module m;
    typedef bit signed [1:-1][0:3] T;
    localparam T P = T'(12'hc3a);
    localparam string t = $typename(P[1]);
    localparam bit b = P[1][0];
    localparam bit [1:0] p = P[1][0 +: 2];
endmodule
