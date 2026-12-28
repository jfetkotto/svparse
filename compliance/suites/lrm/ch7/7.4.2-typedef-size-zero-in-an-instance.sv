// lrm: 7.4.2
// expect: error
// kind: semantic
// error-line: 6
module s #(int N = 2);
  typedef int t [N];
  t a;
endmodule
module m;
  s u ();
  s #(0) v ();
endmodule
