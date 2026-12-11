// lrm: 6.19.1
// expect: pass
module m;
  typedef logic [2:0] three_t;
  typedef enum three_t { A, B } e_t;
  e_t e;
  if ($bits(e) != 3) $error("base is a typedef");
endmodule
