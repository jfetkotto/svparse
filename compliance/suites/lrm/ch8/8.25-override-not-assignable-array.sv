// lrm: 8.25 6.20.2
// expect: error
// kind: semantic
// error-line: 12
// An unpacked array is not assignment compatible with an int (6.22.3), so it
// cannot be the value of an int parameter of a class (6.20.2), here in a
// typedef of the specialization.
module m;
  typedef int a_t [2];
  localparam a_t Q = '{1, 2};
  class C #(int P = 0); int v = P; endclass
  typedef C #(Q) c_t;
  c_t h;
endmodule
