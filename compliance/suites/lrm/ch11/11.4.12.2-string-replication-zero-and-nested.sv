// lrm: 11.4.12.2 6.16
// expect: pass
// Any operand of type string makes the concatenation one, nested too; a
// replication of zero strings in it is an empty string (Table 6-9).
module m;
  localparam int N = 0;
  localparam string S = "ab";
  localparam string A = {"<", {N{S}}, {2{S, {2{"-"}}}}, ">"};
  if (A != "<ab--ab-->" || A.len() != 10) $error("nested");
endmodule
