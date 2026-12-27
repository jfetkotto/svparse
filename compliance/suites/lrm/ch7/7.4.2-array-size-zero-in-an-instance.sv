// lrm: 7.4.2
// expect: error
// kind: semantic
// error-line: 7
module s #(parameter int N = 4) ();
  localparam int L = N - 2;
  int a [L];
  initial a[0] = 1;
endmodule
module m;
  s u ();
  s #(2) v ();
endmodule
