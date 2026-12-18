// lrm: 8.17
// expect: pass
// A base named by a package-qualified name gets its constructor arguments
// from the extends specifier or from super.new.
package p;
  class B; function new(int x); endfunction endclass
  class A extends p::B(1); function new(); endfunction endclass
  class C extends p::B; function new(); super.new(2); endfunction endclass
endpackage
module m;
  p::A a;
  p::C c;
endmodule
