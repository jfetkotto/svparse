// lrm: 32.9
// expect: pass
module m;
  initial $sdf_annotate("a.sdf");
  initial $sdf_annotate("a.sdf", m);
  initial $sdf_annotate("a.sdf", m, "cfg", "log", "MAXIMUM", "1.0:1.0:1.0", "FROM_MTM");
endmodule
