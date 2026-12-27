// lrm: 11.4.14.3
// expect: error
// kind: semantic
// error-line: 8
module s #(parameter int N = 32) ();
  logic [N-1:0] a;
  int b;
  initial a = {>>{b}};
endmodule
module m;
  s u ();
  s #(8) v ();
endmodule
