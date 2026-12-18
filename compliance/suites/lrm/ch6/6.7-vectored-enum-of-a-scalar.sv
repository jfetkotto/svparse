// lrm: 6.7
// expect: error
// kind: semantic
// error-line: 9
// With vectored or scalared there shall be at least one packed dimension, and
// an enum whose base type is a scalar has none (footnote 16 of the
// net_declaration syntax).
module m;
  typedef enum logic {A} e_t; wire vectored e_t c;
endmodule
