// lrm: 23.11
// expect: error
// kind: semantic
module target; logic e; endmodule
module extra; endmodule
bind target extra e ();
