// lrm: 7.2.2
// expect: pass
// A member of an unpacked struct may have a default value.
module m;
  typedef struct { int a = 5; int b = 6; } p_t;
  p_t p;
endmodule
