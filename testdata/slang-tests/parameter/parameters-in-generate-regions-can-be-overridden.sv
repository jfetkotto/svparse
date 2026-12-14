
module m;
    generate
        parameter P = 1;
        localparam L = 3;
    endgenerate
    parameter Q = 5;
endmodule

module n;
    generate parameter P = 1; endgenerate
endmodule

module o #(parameter X = 1);
    generate parameter P = 1; endgenerate
endmodule

module top;
    m #(2, 6) u();
    n v();
    defparam v.P = 7;
    o #(.X(2), .P(3)) w();
endmodule
