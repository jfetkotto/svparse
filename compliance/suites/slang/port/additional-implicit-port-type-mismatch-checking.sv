
module m(input a, output b);
endmodule

module top;
    logic [3:0] a, b;
    m m1(.a, .*);
endmodule
