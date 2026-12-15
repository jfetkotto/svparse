// lrm: 23.11
// expect: error
// kind: semantic
// error-line: 6
module extra; endmodule
bind nosuch extra e ();
