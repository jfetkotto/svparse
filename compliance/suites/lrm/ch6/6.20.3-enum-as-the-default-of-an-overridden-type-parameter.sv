// lrm: 6.20.3 6.19 23.10
// expect: pass
// The text of the default declares the names. An override gives the parameter
// another type and takes no declaration away.
module m #(parameter type T = enum {A = 7, B}) ();
  localparam int x = B;
  T t;
  if (x != 8) $error("B = %0d", x);
  if ($bits(t) != 8) $error("t = %0d", $bits(t));
endmodule
module top;
  m #(.T(byte)) u ();
endmodule
