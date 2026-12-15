
module n ({b[1:4], a});
    input tri0 a;
    input tri1 [3:0] b;
endmodule

module top;
    wire [1:0] c;
    n n1(c);
endmodule
