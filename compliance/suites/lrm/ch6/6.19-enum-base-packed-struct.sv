// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 8
// A type_identifier is an enum base only if it denotes an integer atom or vector type (footnote 19).
module m;
  typedef struct packed { logic [1:0] a; } s_t;
  typedef enum s_t {A, B} e_t;
  e_t e;
endmodule
