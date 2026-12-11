// lrm: 7.3.1
// expect: pass
// All members of a packed union have the same width and share the bits.
module m;
  typedef union packed { logic [7:0] b; struct packed { logic [3:0] hi, lo; } n; } u_t;
  localparam u_t U = 8'hA5;
  if (U.b !== 8'hA5) $error("b");
  if (U.n.hi !== 4'hA || U.n.lo !== 4'h5) $error("n");
  if ($bits(u_t) != 8) $error("width");
endmodule
