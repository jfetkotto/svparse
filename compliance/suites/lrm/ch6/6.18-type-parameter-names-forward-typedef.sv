// lrm: 6.18 6.20.3
// expect: pass
module m;
  typedef c_t;
  localparam type T = c_t;
  typedef T q_t [$];
  typedef int c_t;
  q_t q;
  if ($bits(T) != 32) $error("T is int");
endmodule
