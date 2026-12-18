// lrm: 6.19
// expect: pass
module m;
  typedef enum { A, B } e_t;
  e_t e;
  if ($bits(e) != 32) $error("default base type is int");
  if (type(e_t) == type(int)) $error("an enum is not its base type");
endmodule
