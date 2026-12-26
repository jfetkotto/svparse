// lrm: 11.4.12.2 11.4.12.1
// expect: pass
// Any operand of type string makes the concatenation one, nested and with a
// zero multiplier too.
module m;
  localparam int N = 0;
  localparam string S = "ab";
  localparam string A = {"<", {N{S}}, {2{S, {2{"-"}}}}, ">"};
  if (A != "<ab--ab-->" || A.len() != 10) $error("nested");
endmodule
