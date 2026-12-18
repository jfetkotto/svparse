// lrm: 6.7.1
// expect: error
// kind: semantic
// error-line: 8
// A packed struct whose members are all 2-state is 2-state, so it is not a net type.
module m #(parameter type T = logic);
  typedef struct packed { bit a; } p_t;
  wire p_t x;
endmodule
