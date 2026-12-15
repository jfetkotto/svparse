// lrm: 11.10
// expect: pass
// A string literal in an expression is an unsigned packed array of 8-bit
// characters.
module m;
  localparam logic [8*3-1:0] A = "abc";
  if (A !== 24'h616263) $error("abc is %h", A);
  if ($bits("abc") != 24) $error("width");
endmodule
