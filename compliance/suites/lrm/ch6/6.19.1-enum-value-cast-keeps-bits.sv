// lrm: 6.19.1
// expect: pass
// An enum value is cast to the base type; it is an error only if the cast
// drops bits that matter, so -1 is the all-ones value of a 32-bit unsigned
// base and -8 fits a signed 4-bit one.
module m;
  typedef enum bit [31:0] { ALL = -1 } e1_t;
  typedef enum int unsigned { ALL2 = -1 } e2_t;
  typedef enum bit signed [3:0] { LOW = -8, HIGH = 7 } e3_t;
  if (ALL != 32'hFFFF_FFFF) $error("ALL");
  if (LOW != -8 || HIGH != 7) $error("signed 4-bit");
endmodule
