// lrm: A.2.1.3
// expect: pass
// Type declarations: typedefs of types, structs, unions and enums, forward
// typedefs, nettypes, and typedefs with unpacked dimensions.
module m;
  typedef logic ti1;
  typedef enum {X, Y} e1;
  typedef struct { int a; } s1;
  typedef union { int a; } u1;
  typedef class cc;
  typedef interface class ic;
  class cc; endclass
  interface class ic; endclass
  typedef ti1 arr_t [3];
  nettype real nt;
  nettype ti1 nt2 with fn;
  function ti1 fn(input ti1 driver []); return driver[0]; endfunction
endmodule
