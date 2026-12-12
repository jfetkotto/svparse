// lrm: 6.5 9.2
// expect: pass
// Procedural assignment from several processes is legal for a plain
// variable (always_comb and always_ff are the ones that restrict it).
module m;
  logic v;
  initial v = 1'b0;
  always #5 v = ~v;
endmodule
