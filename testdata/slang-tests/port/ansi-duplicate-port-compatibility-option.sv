
module m(input a, output b);
    wire [31:0] a;
    logic [31:0] b;
    assign b = a;
endmodule

module top;
    logic [31:0] a, b;
    m m1(.a, .b);
endmodule
