// lrm: 23.3.3.1 23.3.3
// expect: pass
// An input net driven inside its module is coerced to inout (with a
// warning) instead of being an error.
module sub (input wire a);
  assign a = 1'b0;
endmodule
module top;
  wire w;
  sub u (w);
endmodule
