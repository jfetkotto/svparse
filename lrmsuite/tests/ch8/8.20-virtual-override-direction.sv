// lrm: 8.20
// expect: error
// kind: semantic
// error-line: 7
module m;
  class A; virtual function void f(input int a); endfunction endclass
  class B extends A; virtual function void f(output int a); endfunction endclass
endmodule
