
`define ID(x) x
`define ADD(x) x + 1
`define DECL logic q;
`define DECLN(n) logic n;
module top;
    int a, b;
    initial a = `ID(b);
    initial a = `ADD(b);
    `DECL
    `DECLN(r)
endmodule
