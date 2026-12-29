// lrm: 23.11
// expect: error
// kind: semantic
// error-line: 13
// top.t.c is itself a bound instance, so nothing is bound underneath it.
module extra;
endmodule
module check;
endmodule
module target;
endmodule
bind top.t check c ();
bind top.t.c extra e ();
module top;
  target t ();
endmodule
