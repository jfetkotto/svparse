// lrm: 6.6.5
// expect: pass
// An undriven tri0 reads 0 and an undriven tri1 reads 1.
module m;
  tri0 t0;
  tri1 t1;
  tri0 [3:0] v0;
  initial #1 if (t0 !== 1'b0 || t1 !== 1'b1 || v0 !== 4'b0) $error("pull values");
endmodule
