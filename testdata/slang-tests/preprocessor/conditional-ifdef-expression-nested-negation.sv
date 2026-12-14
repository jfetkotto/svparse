
`define A

`ifdef (!!A)
NEG1
`endif
`ifdef (! !A)
NEG2
`endif
`ifdef (A && !!A)
NEG3
`endif
`ifdef (!!!A)
BAD1
`else
NEG4
`endif
`ifdef (!!C)
BAD2
`endif
