// lrm: 6.7.1
// expect: error
// kind: semantic
// error-line: 8
// Given bit, the packed array and the struct are not 4-state, so not net types.
module sub #(parameter type T = logic);
  typedef struct packed { T a; } p_t;
  wire T [1:0] w;
endmodule
module top;
  sub #(.T(bit)) u ();
endmodule
