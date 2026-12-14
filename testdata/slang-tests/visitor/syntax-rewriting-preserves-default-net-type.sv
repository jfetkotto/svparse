
module m(input a, output b);
    assign w = a;
    assign b = w;
endmodule

`default_nettype none
`resetall

module n(input a, output b);
    assign w = a;
    assign b = w;
endmodule
