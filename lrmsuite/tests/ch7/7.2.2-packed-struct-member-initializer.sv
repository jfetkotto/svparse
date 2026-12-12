// lrm: 7.2.2
// expect: error
// kind: semantic
// error-line: 7
// A member of a packed struct cannot have a default value.
module m;
  typedef struct packed { int a = 1; } s_t;
endmodule
