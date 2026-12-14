
module c(inout wire [1:0] i); endmodule
module d(input wire [2:0] i); endmodule

module top;
    interconnect a, b, e;
    wire w;
    c c1({a, b});
    d d1({a, {b, e}});

    c c2({a, w});
    c c3({2{a}});
    assign w = {a, b};
endmodule
