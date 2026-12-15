// lrm: 6.6.7
// expect: pass
// The data type of a nettype may be any integral type, 2-state or 4-state (an
// enum, packed array, packed struct or union included), a real, or a fixed
// size unpacked array, struct or union of these.
module m;
  typedef enum { A, B } e_t;
  typedef union packed { bit [1:0] a; bit [1:0] b; } pu_t;
  typedef int arr_t [2];
  typedef struct { int i; real r; } s_t;
  typedef union { int i; real r; } u_t;
  nettype bit bit_nt;
  nettype int int_nt;
  nettype byte byte_nt;
  nettype shortint shortint_nt;
  nettype longint longint_nt;
  nettype bit [3:0] vec_nt;
  nettype e_t enum_nt;
  nettype pu_t union_nt;
  nettype arr_t array_nt;
  nettype s_t struct_nt;
  nettype u_t unpacked_union_nt;
  int_nt a;
  vec_nt b;
  enum_nt c;
  array_nt d;
  struct_nt e;
endmodule
