
`define A(a, b) $error(`"\"a\"`");
`define B(a, b) a + b

module m;
    localparam int x = `B(a,
    `A(a, b)
endmodule
