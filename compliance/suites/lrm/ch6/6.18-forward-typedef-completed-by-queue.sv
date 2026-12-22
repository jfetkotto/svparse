// lrm: 6.18
// expect: pass
module m;
  typedef c_t;
  typedef int c_t [$];
  c_t q;
  localparam c_t Q = '{1, 2, 3};
  if (Q.size() != 3) $error("c_t is a queue of int");
endmodule
