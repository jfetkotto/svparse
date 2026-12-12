// lrm: 7.2.1
// expect: pass
// "packed signed" makes the whole struct signed; members keep their own sign.
module m;
  typedef struct packed signed { logic [3:0] a; logic [3:0] b; } s_t;
  typedef struct packed unsigned { logic [3:0] a; logic [3:0] b; } u_t;
  localparam s_t S = 8'hFF;
  localparam u_t U = 8'hFF;
  if (S != -1) $error("signed");
  if (U != 255) $error("unsigned");
endmodule
