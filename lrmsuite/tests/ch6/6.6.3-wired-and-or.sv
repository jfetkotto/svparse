// lrm: 6.6.3
// expect: pass
// A wand resolves two drivers with AND and a wor with OR.
module m;
  wand wa;
  wor wo;
  assign wa = 1'b1;
  assign wa = 1'b0;
  assign wo = 1'b1;
  assign wo = 1'b0;
  initial #1 if (wa !== 1'b0 || wo !== 1'b1) $error("wired resolution");
endmodule
