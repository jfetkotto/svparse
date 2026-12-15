
`define PASS(asdf) asdf

module m;
    struct { bit c; } b;
    int j = (b).c `PASS([1]);
endmodule
