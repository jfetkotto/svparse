// lrm: 26.2
// expect: error
// kind: semantic
// error-line: 9
// The right-hand side of the typedef is above its name, so it names the type of
// the compilation unit, which a package shall not refer to.
typedef int u_t;
package p;
  typedef u_t u_t;
endpackage
module m;
  p::u_t v;
endmodule
