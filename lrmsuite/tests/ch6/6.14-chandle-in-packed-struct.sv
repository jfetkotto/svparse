// lrm: 6.14 7.2.1
// expect: error
// kind: semantic
// error-line: 6
module m;
  typedef struct packed { chandle h; } s_t;
endmodule
