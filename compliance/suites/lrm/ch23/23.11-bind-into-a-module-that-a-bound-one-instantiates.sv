// lrm: 23.11
// expect: error
// kind: semantic
// error-line: 17
// helper is instantiated in top, and in check, which is a bound instance.
module extra;
endmodule
module helper;
endmodule
module check;
  helper h ();
endmodule
module top;
  helper h ();
endmodule
bind top check c ();
bind helper extra e ();
