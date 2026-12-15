// lrm: 8.21
// expect: error
// kind: syntax
// error-line: 6
module m;
  virtual class A; pure virtual function void f(); endfunction endclass
endmodule
