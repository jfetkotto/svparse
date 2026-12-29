// lrm: 23.11 23.4 23.6
// expect: pass
// The bind puts its instance of the outer inner into top.t alone. The one nested in
// other is another module, which nothing instantiates.
module inner;
endmodule
module target;
endmodule
module other;
  module inner;
    int x;
  endmodule
  initial inner.x = 1;
endmodule
module top;
  target t ();
  other o ();
endmodule
bind top.t inner b ();
