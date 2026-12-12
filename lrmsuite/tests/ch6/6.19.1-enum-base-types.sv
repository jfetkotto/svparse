// lrm: 6.19.1
// expect: pass
module m;
  typedef enum bit [1:0] { A, B, C } e1_t;
  typedef enum logic [3:0] { D = 4'hF, E = 0 } e2_t;
  typedef enum byte { F = -1, G } e3_t;
  typedef enum shortint unsigned { H = 16'hFFFF } e4_t;
  typedef enum integer { I, J } e5_t;
  e1_t a; e2_t b; e3_t c; e4_t d;
  if ($bits(a) != 2 || $bits(b) != 4 || $bits(c) != 8 || $bits(d) != 16) $error("bases");
  if (F != -1 || G != 0) $error("signed base");
endmodule
