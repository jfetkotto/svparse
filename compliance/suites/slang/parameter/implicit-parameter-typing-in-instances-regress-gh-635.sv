
module m;
    localparam WIDE=32'h12345678;

    n #(.P(WIDE[31:16])) n1 ();
    n #(.P(WIDE[15:0]))  n2 ();
endmodule

module n #(parameter P=0) ();
    int i = P[15:0];
endmodule
