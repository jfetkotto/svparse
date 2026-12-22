// lrm: 23.11 26.3
// expect: pass
// The bind is written above tgt, but its actuals are resolved as if the
// instance stood at the end of tgt: a_t is tgt's int, not the shortint of the
// compilation unit, which a bind statement does not see.
typedef shortint a_t;
bind tgt chk #(.W($bits(a_t))) u();
module chk #(int W = 0);
  if (W != 32) $error("W");
endmodule
module tgt;
  typedef int a_t;
  a_t v;
endmodule
module top;
  tgt t();
endmodule
