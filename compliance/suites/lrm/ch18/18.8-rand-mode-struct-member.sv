// lrm: 18.8 7.2
// expect: pass
// rand_mode and constraint_mode are not keywords: a struct may have members
// of those names, which are assigned like any other member.
module m;
  typedef struct { int rand_mode; int constraint_mode; } s_t;
  s_t s;
  initial begin
    s.rand_mode = 1;
    s.constraint_mode = 2;
  end
endmodule
