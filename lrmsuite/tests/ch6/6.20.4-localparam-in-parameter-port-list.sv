// lrm: 6.20.4
// expect: pass
// A localparam may sit in a parameter port list; it is not overridable.
module m #(parameter int A = 1, localparam int B = A + 1) ();
  if (B != A + 1) $error("B");
endmodule
module n;
  m #(.A(4)) c ();
endmodule
