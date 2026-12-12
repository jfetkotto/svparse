// lrm: 18.6.1
// expect: error
// kind: semantic
// error-line: 9
module m;
  class C; rand int a; endclass
  int outside;
  C c;
  initial void'(c.randomize(outside));
endmodule
