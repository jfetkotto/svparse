// lrm: 8.26.5
// expect: error
// kind: semantic
// error-line: 9
module m;
  interface class I; endclass
  class C implements I; endclass
  I i; C c;
  initial c = i;
endmodule
