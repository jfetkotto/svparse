// lrm: 8.17
// expect: error
// kind: semantic
// error-line: 8
// The base constructor needs an argument that the derived one does not give.
module m;
  class A; function new(int a); endfunction endclass
  class B extends A; function new(); endfunction endclass
endmodule
