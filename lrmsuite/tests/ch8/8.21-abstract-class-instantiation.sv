// lrm: 8.21
// expect: error
// kind: semantic
// error-line: 8
module m;
  virtual class A; endclass
  A a;
  initial a = new;
endmodule
