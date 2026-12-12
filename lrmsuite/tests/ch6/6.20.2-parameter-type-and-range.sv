// lrm: 6.20.2
// expect: pass
// A parameter with a type or range converts its value to it; one without
// takes the type of the value it is given.
module child #(parameter byte P = 0, parameter [3:0] Q = 0, parameter R = 0) ();
  localparam int WP = $bits(P), WQ = $bits(Q);
  if (WP != 8 || WQ != 4) $error("declared types win");
  if (P != -1) $error("byte converts 255 to -1");
  if (Q != 4'h5) $error("range truncates");
  if ($bits(R) != 16) $error("untyped takes the override's type");
endmodule
module m;
  child #(.P(255), .Q(8'h35), .R(16'h1234)) c ();
endmodule
