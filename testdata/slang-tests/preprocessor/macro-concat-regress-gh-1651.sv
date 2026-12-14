
`define FOO(a) a``30.value

module m;
    struct { int value; } a30;
    int i;
    assign i = `FOO(a);
endmodule
