// lrm: 6.20.3 6.19 23.9
// expect: pass
// An enum given as the value of a type parameter declares its names in the
// scope of the declaration: the module, or the body.
module m #(parameter type T = enum {A = 7, B}) ();
  localparam T x = B;
  localparam type E = enum {C0, C1};
  localparam E v = C1;
  E e;
  assign e = C0;
  if (x != 8) $error("B = %0d", x);
  if (v != 1) $error("C1 = %0d", v);
endmodule
module top;
  m u ();
endmodule
