// lrm: 12.4.2
// expect: error
// kind: syntax
// error-line: 8
// The qualifier applies to the first if of a chain, not to a later else if.
module m;
  int a, b;
  initial if (a) b = 1; else unique if (b) a = 2;
endmodule
