// lrm: 5.12
// expect: pass
// A value is a constant expression.
module m;
  (* width = 4 + 4, name = "x" *) logic a;
  (* value = 2**3 *) logic b;
endmodule
