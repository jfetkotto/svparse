// lrm: 23.11
// expect: pass
// The names differ in t, and u is another target.
module check;
endmodule
module target;
endmodule
module top;
  target t ();
  target u ();
endmodule
bind target check c ();
bind target check d ();
bind top.t check e ();
bind target : top.u check e ();
