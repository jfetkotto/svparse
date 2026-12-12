// lrm: 8.26.2
// expect: error
// kind: semantic
// error-line: 8
// "implements" names interface classes.
module m;
  class A; endclass
  class B implements A; endclass
endmodule
