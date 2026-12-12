// lrm: 8.14 8.20
// expect: error
// kind: semantic
// error-line: 8
// A virtual method's override must have a matching signature.
module m;
  class A; virtual function int f(int a); return a; endfunction endclass
  class B extends A; virtual function int f(real a); return 0; endfunction endclass
endmodule
