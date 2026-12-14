
module m;
    wire [15:0] a = { 8 << $clog2(8 << 22) {a} };
    wire [15:0] b = { 32'h7fffffff {16'd0} };
endmodule
