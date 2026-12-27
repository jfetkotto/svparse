// lrm: 11.4.14.2
// expect: error
// kind: semantic
// error-line: 7
module s #(int N = 4);
  int a, b;
  initial a = {<< N {b}};
endmodule
module m;
  s u ();
  s #(0) v ();
endmodule
