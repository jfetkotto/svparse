// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 7
// With a 1-bit base the third name overflows (it is an error to increment the maximum value).
module sub #(parameter type T = logic [1:0]);
  typedef enum T {A, B, C} e_t;
  e_t e;
endmodule
module top;
  sub #(.T(logic)) u ();
endmodule
