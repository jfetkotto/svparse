// lrm: 8.26.2 8.26.7
// expect: error
// kind: semantic
// error-line: 7
module m;
  interface class I; pure virtual function void f(); endclass
  class C implements I; endclass
endmodule
