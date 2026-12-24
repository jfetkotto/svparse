// lrm: 22.6 22.2
// expect: error
// kind: syntax
// error-line: 9
// A compiler directive is all on one line unless its clause says otherwise
// (22.2), and 22.6 does not.
`define A
`define B
`ifdef (A &&
        B)
`endif
module m; endmodule
