
`define FOO(x, y) \
    `ifndef x \
        `define x (y) \
    `endif

`FOO(baz,
    1 ?
        0 :
        1)

module m;
    int i = `baz;
endmodule
