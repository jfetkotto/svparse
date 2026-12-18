// lrm: 8.17
// expect: error
// kind: semantic
// error-line: 9
// The base constructor, of a base named by a package-qualified name, needs an
// argument that the derived one does not give.
package p;
  class B; function new(int x); endfunction endclass
  class A extends p::B; function new(); endfunction endclass
endpackage
module m;
  p::A h;
endmodule
