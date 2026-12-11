// lrm: 23.3.3.7
// expect: pass
module sub (inout wand w); endmodule
module top;
  wand x;
  wire y;
  sub u1 (x);
  sub u2 (y);
endmodule
