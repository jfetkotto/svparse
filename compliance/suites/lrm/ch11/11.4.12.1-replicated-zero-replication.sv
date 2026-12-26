// lrm: 11.4.12.1 11.4.12.2
// expect: pass
// A replication with a multiplier of zero has a size of zero and is ignored
// beside another operand, in a replication as in a concatenation, whatever is in
// it.
module m;
  localparam int N = 0;
  localparam bit [31:0] A = {2{8'h41, {N{"b"}}}};
  localparam bit [31:0] B = {2{8'h41, {N{8'h1}}}};
  localparam bit [31:0] C = {8'h41, {N{"a", {N{"b"}}}}};
  localparam string S = "s";
  localparam string D = {2{"a", {N{"b"}}}};
  localparam string E = {2{S, {N{8'h1}}}};
  if (A != 32'h4141 || B != 32'h4141 || C != 32'h41) $error("vector");
  if (D != "aa" || E != "ss") $error("string");
endmodule
