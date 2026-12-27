// lrm: 10.9.1
// expect: error
// kind: semantic
// error-line: 7
module s #(parameter int N = 3) ();
  int a [N];
  initial a = '{2: 1, default: 0};
endmodule
module m;
  s u ();
  s #(2) v ();
endmodule
