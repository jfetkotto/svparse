
`define A
`define B

`ifdef (C && A || B)
PREC1
`endif
`ifdef (A || C && B)
PREC2
`endif
`ifdef (A && B || C && B)
PREC3
`endif
