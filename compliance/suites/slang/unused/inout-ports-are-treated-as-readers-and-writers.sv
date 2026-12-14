
module m(inout wire a);
    wire local_a;
    pullup(local_a);
    tranif1(a, local_a, 1'b1);
endmodule

module top;
    wire a;
    m m1(.*);
    m m2(.*);
endmodule
