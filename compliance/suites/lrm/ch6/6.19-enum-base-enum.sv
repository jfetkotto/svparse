// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 8
// An enum is not an integer atom or vector type, so it is not an enum base (footnote 19).
module m;
  typedef enum logic [1:0] {Z0, Z1} z_t;
  typedef enum z_t {C, D} e_t;
  e_t e;
endmodule
