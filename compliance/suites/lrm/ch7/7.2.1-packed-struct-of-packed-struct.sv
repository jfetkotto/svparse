// lrm: 7.2.1
// expect: pass
module m;
  typedef struct packed { logic [1:0] a; logic [1:0] b; } inner_t;
  typedef struct packed { inner_t x; inner_t y; } outer_t;
  if ($bits(outer_t) != 8) $error("nested width");
  localparam outer_t P = 8'b11_01_10_00;
  if (P.x.a !== 2'b11 || P.y.b !== 2'b00) $error("nested members");
endmodule
