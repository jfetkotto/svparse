// lrm: 23.11 3.13
// expect: error
// kind: semantic
// error-line: 14
// Both binds put an instance called c into top.t.
module check;
endmodule
module target;
endmodule
module top;
  target t ();
endmodule
bind target check c ();
bind target check c ();
