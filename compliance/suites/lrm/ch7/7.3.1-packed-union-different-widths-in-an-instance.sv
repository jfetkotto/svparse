// lrm: 7.3.1
// expect: error
// kind: semantic
// error-line: 6
module s #(parameter int N = 5) ();
  union packed { logic [N-1:0] a; logic [4:0] b; } x;
  initial x.a = '1;
endmodule
module m;
  s u ();
  s #(2) v ();
endmodule
