
module m(input int a, output int b, ref c);
endmodule

module top;
    localparam int a = 1;
    localparam int b = 2;
    wire c;
    m m1(.a, .b, .c);
endmodule
