// lrm: 6.20.2 23.10.1
// expect: pass
// The defparam supplies the final value, replacing the one-bit default.
module child #(parameter P = 1'b0);
  if ($bits(P) < 32) $error("width %0d", $bits(P));
endmodule

module top;
  child d();
  defparam d.P = '1;
endmodule
