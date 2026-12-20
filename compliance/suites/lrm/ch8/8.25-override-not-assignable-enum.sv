// lrm: 8.25 6.20.2
// expect: error
// kind: semantic
// error-line: 11
// The value given to a class parameter with an explicit type shall be
// assignment compatible with it (6.20.2): an int is not assignable to an
// enum without a cast (6.19.3).
module m;
  typedef enum {X, Y} e_t;
  class C #(e_t P = X); int v = P; endclass
  C #(1) a;
  C #(Y) b;
  initial begin b = new; b.v = 1; end
endmodule
