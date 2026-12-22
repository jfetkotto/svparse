// lrm: 6.18 26.3
// expect: error
// kind: semantic
// error-line: 9
// The typedef of a_t is below the reference, so the reference finds the
// parameter a_t of the compilation unit, which is not a type.
parameter a_t = 3;
module m;
  a_t x;
  typedef byte a_t;
  initial $display(x);
endmodule
