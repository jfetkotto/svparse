// lrm: 6.19 7.4.1
// expect: error
// kind: semantic
// error-line: 9
// b_t [3:0] is a packed array not declared signed, so as an enum base it is
// unsigned even though b_t is (LRM 7.4.1), and -2 does not fit it.
module m;
  typedef reg signed b_t;
  typedef enum b_t [3:0] { A = -2 } e_t;
endmodule
