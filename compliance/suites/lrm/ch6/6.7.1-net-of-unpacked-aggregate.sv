// lrm: 6.7.1
// expect: pass
// A net may be a fixed-size unpacked array, struct or union whose elements each
// have a valid data type for a net, however deeply they nest.
module m;
  typedef struct { logic a; integer b; } s_t;
  typedef union { logic [3:0] x; logic [1:0] y; } u_t;
  typedef logic a_t [2];
  typedef struct packed { logic c; bit d; } p_t;
  typedef struct { s_t s [2]; u_t u; a_t a; p_t p; } n_t;
  wire s_t w1;
  wire u_t w2;
  tri a_t w3;
  wire n_t w4 [3];
endmodule
