// lrm: 5.6.1 6.19.5.6
// expect: pass
// The name of an enum member declared escaped has no backslash: the
// backslash is not part of the identifier.
module m;
  typedef enum { \A , \a+b , C } e_t;
  localparam e_t E = \a+b ;
  localparam e_t F = A;
  if (E.name() != "a+b") $error("name of a+b");
  if (F.name() != "A") $error("name of A");
endmodule
