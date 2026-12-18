
module top;
    typedef bit signed [3:0] sb4;
    typedef bit signed sb;
    localparam sb4 [1:0] P2 = '1;
    localparam bit signed [1:0][3:0] P3 = '1;
    sb [3:0] v1;
    bit signed [3:0] v2;

    localparam string s1 = $typename(P2);
    localparam string s2 = $typename(P3);
    localparam string s3 = $typename(v1);
    localparam string s4 = $typename(v2);
    localparam bit m1 = type(P2) == type(P3);
    localparam bit m2 = type(v1) == type(v2);
endmodule
