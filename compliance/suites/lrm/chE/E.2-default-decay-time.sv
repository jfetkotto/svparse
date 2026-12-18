// lrm: E.2 E.1
// expect: pass
// `default_decay_time sets the charge decay time of trireg nets, or
// infinite.
`default_decay_time 10
`default_decay_time infinite
`default_decay_time 1.5
module m; trireg t; endmodule
