// lrm: 13.5 23.3.2
// expect: error
// kind: semantic
// error-line: 12
// o[1].v names the variable v of an element of the instance array o, not a
// task or function (Syntax 13-3).
module other;
  int v;
endmodule
module top;
  other o [2] ();
  initial o[1].v(1);
endmodule
