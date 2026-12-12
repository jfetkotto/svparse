// lrm: 6.16.1 6.16
// expect: pass
// len() is the number of characters, 0 for the empty string.
module m;
  localparam string S = "Hello";
  if (S.len() != 5) $error("len");
  if (string'("").len() != 0) $error("len of empty");
endmodule
