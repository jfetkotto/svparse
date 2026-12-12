package p;
  typedef logic [3:0] pkg_t;           // a package's typedefs are for importers
endpackage
module top;
  typedef logic [3:0] a_t;
  typedef struct packed { a_t f; } s_t;
  typedef logic [7:0] b_t;
  typedef int c_t;
  s_t s;
  logic [7:0] v = b_t'(1);
  int n = $bits(c_t);
endmodule
