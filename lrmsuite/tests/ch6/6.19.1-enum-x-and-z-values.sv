// lrm: 6.19.1
// expect: pass
// A 4-state base type lets a member be x or z.
module m;
  typedef enum logic [1:0] { U = 2'bx, Z = 2'bz, ONE = 2'b01 } e_t;
  if (U !== 2'bxx) $error("x");
  if (Z !== 2'bzz) $error("z");
endmodule
