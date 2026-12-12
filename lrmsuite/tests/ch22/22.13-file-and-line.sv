// lrm: 22.13
// expect: pass
module m;
  string f = `__FILE__;
  localparam int l = `__LINE__;
  if (l != 5) $error("line %0d", l);
endmodule
