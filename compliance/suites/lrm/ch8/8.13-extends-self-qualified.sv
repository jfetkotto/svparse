// lrm: 8.13
// expect: error
// kind: semantic
// error-line: 7
// A class whose base, named by a package-qualified name, is the class itself.
package p;
  class A extends p::A; endclass
endpackage
module m;
  p::A h;
endmodule
