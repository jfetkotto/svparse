
`define PASS(asdf, barr) asdf barr

module m;
    int i;
    int j = `PASS(i + , null);
endmodule
