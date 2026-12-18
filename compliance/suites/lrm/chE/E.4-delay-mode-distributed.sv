// lrm: E.4 E.1
// expect: pass
// `delay_mode_distributed uses the delays of nets and gates only.
`delay_mode_distributed
module m; wire #5 w; endmodule
