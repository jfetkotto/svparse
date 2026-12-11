// lrm: 6.18
// expect: pass
module m;
  typedef int myint;
  typedef myint [3:0] arr_t [2];
  typedef logic [7:0] byte_t;
  typedef byte_t bytes_t [4];
  myint a;
  byte_t b;
  bytes_t c;
  if ($bits(a) != 32 || $bits(b) != 8 || $bits(c) != 32) $error("typedef widths");
endmodule
