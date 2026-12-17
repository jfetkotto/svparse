// lrm: 6.7.1
// expect: pass
// A net may be an unpacked struct or array whose members and elements have the
// type a type parameter gives, here a 4-state one.
module m #(parameter type T = logic);
  typedef struct { T a; } s_t;
  typedef T arr_t [2];
  wire s_t w1;
  wire arr_t w2;
endmodule
