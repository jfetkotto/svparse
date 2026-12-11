// lrm: 5.10 10.9.2
// expect: pass
// A structure literal is an assignment pattern: by position, by member name,
// or by type with a default.
module m;
  typedef struct { int a; shortint b; } ab_t;
  ab_t s1 = '{1, 2};
  ab_t s2 = '{a: 3, b: 4};
  ab_t s3 = '{default: 5};
  ab_t s4 = '{int: 6, shortint: 7};
  localparam ab_t P = '{a: 8, b: 9};
  if (P.a != 8 || P.b != 9) $error("member names");
endmodule
