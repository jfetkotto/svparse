// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 7
// A type parameter is a legal enum base only if it is given an integer type.
module sub #(parameter type T = logic);
  typedef enum T {A, B} e_t;
  e_t e;
endmodule
module top;
  sub #(.T(real)) u ();
endmodule
