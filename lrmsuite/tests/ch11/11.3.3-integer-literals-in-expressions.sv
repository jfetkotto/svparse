// lrm: 11.3.3
// expect: pass
// An unsized literal is at least 32 bits, and operands of a concatenation are
// self-determined, so ~0 here has exactly 32 bits set.
module m;
  localparam bit [32:0] A = {1'b0, ~0};
  localparam bit [1:0] C = {1'b0, ~1'b0};
  if ($bits(~0) != 32) $error("an unsized literal has 32 bits");
  if (A !== 33'h0_FFFF_FFFF) $error("~0 %h", A);
  if (C !== 2'b01) $error("~1'b0 %h", C);
endmodule
