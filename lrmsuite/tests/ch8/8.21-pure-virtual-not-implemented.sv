// lrm: 8.21
// expect: error
// kind: semantic
// error-line: 8
// A class that does not implement every pure virtual method is abstract.
module m;
  virtual class A; pure virtual function void f(); endclass
  class B extends A; endclass
endmodule
