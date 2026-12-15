// lrm: E.6 E.1
// expect: pass
// `delay_mode_unit makes every nonzero delay one unit.
`delay_mode_unit
module m; wire #5 w; endmodule
