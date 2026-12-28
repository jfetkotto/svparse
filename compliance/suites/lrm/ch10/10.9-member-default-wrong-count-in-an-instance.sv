// lrm: 10.9, 7.2.2
// expect: error
// kind: semantic
// error-line: 6
module s #(parameter int N = 3) ();
  struct { int a [N] = '{1, 2, 3}; } x;
endmodule
module m;
  s u ();
  s #(2) v ();
endmodule
