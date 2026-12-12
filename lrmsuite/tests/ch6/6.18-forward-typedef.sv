// lrm: 6.18
// expect: pass
// A forward typedef names a type that is declared later.
module m;
  typedef e_t;
  typedef enum { A, B } e_t;
  typedef struct s_t;
  typedef struct { int x; } s_t;
  typedef union u_t;
  typedef union { int x; } u_t;
  typedef class c_t;
  class c_t; endclass
  c_t h;
endmodule
