// lrm: 5.6.1 23.10
// expect: pass
// A parameter is overridden by name, and by defparam, whichever of the
// parameter and the override is escaped.
module sub #(parameter int \W = 1, parameter int V = 2) ();
  logic [W-1:0] x;
  logic [\V -1:0] y;
  if ($bits(x) != 4 && $bits(x) != 6) $error("W");
endmodule
module m;
  sub #(.W(4), .\V (5)) u1();
  sub #(.\W (6)) u2();
  defparam u2.\V = 7;
endmodule
