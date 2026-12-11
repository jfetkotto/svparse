// lrm: 18.6.1
// expect: error
// kind: semantic
module m;
  class C; rand int a; endclass
  int outside;
  C c;
  initial void'(c.randomize(outside));
endmodule
