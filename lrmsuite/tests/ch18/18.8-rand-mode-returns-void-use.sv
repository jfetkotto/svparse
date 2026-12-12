// lrm: 18.8
// expect: error
// kind: semantic
// error-line: 9
// rand_mode as a task takes one argument.
module m;
  class C; rand int a; endclass
  C c;
  initial c.a.rand_mode(0, 1);
endmodule
