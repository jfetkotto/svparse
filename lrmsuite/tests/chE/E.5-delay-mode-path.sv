// lrm: E.5 E.1
// expect: pass
// `delay_mode_path uses only module path delays.
`delay_mode_path
module m; wire #5 w; endmodule
