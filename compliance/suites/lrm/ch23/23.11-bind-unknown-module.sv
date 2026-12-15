// lrm: 23.11
// expect: error
// kind: semantic
// error-line: 6
module target; endmodule
bind target nosuch e ();
