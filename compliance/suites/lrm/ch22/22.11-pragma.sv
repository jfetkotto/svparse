// lrm: 22.11 22.11.1
// expect: pass
`pragma protect begin_protected
`pragma protect end_protected
`pragma reset foo
`pragma resetall
module m; endmodule
