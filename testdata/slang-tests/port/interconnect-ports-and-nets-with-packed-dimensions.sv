
module m1(input interconnect [3:0] a);
endmodule

module m2(input wire [3:0] a);
endmodule

module m3(input wire [1:0] a);
endmodule

module top;
    wire [3:0] w;
    m1 u1(w);

    interconnect [3:0] x;
    m2 u2(x);
    m3 u3(x[1:0]);
    m3 u4(x[0+:2]);
    m3 u5(x[1]);

    interconnect y [3:0];
    m3 u6(y[1]);
endmodule
