// lrm: 6.18 26.3
// expect: error
// kind: semantic
// error-line: 12
// K's own a_t replaces the one it inherits from B, so the right-hand side,
// above K's declaration, sees no a_t in K and none outside: the typedef can
// only name itself, before its declaration.
class B;
  typedef int a_t;
endclass
class K extends B;
  typedef a_t a_t;
  a_t x;
endclass
module m;
  K k;
endmodule
