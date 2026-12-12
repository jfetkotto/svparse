// lrm: 23.4
// expect: pass
// A nested module is visible only inside its enclosing module.
module outer;
  module inner; endmodule
  inner u ();
endmodule
module other;
endmodule
