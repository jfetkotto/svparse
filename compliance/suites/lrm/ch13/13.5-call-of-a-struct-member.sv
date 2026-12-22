// lrm: 13.5 7.2
// expect: error
// kind: semantic
// error-line: 10
// s.a is a member of a struct, which holds a value: it is not a task or
// function (Syntax 13-3).
module m;
  typedef struct { int a; } s_t;
  s_t s;
  initial s.a(1);
endmodule
