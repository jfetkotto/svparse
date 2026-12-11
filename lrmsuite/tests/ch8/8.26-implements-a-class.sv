// lrm: 8.26.2
// expect: error
// kind: semantic
// "implements" names interface classes.
module m;
  class A; endclass
  class B implements A; endclass
endmodule
