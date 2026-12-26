// lrm: 11.4.12.1
// expect: error
// kind: semantic
// error-line: 9 10
// A replication of bits with a multiplier of zero needs an operand with a
// positive size beside it, which no empty string is.
module m;
  localparam string S = "ab";
  localparam string A = {{0{8'h1}}, {0{"ab"}}};
  localparam string B = {{0{8'h1}}, {0{S}}};
  if (A != B) $error("differ");
endmodule
