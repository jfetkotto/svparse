// lrm: A.2.1.1
// expect: pass
// A parameter, localparam or specparam declares one or more names; a type
// parameter takes a type.
module m #(parameter int a = 1, b = 2, parameter type t = int, localparam c = 3) ();
  parameter p1 = 1, p2 = 2;
  localparam lp = 1;
  specparam sp = 1;
endmodule
