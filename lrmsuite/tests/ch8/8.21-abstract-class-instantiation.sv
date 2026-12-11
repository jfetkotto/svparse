// lrm: 8.21
// expect: error
// kind: semantic
module m;
  virtual class A; endclass
  A a;
  initial a = new;
endmodule
