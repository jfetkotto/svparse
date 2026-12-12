// lrm: 23.11
// expect: error
// kind: semantic
// error-line: 7
module target; logic e; endmodule
module extra; endmodule
bind target extra e ();
