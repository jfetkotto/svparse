// lrm: 6.16 11.4.12.2
// expect: pass
// A replication of strings with a multiplier of zero is the empty string, also
// alone (Table 6-9). 11.4.12.1 asks for an operand with bits only of vectors.
module m;
  parameter int N = 0;
  localparam string S = "ab";
  localparam string A = {0{S}}, B = {N{S, "c"}}, C = {0{"ab"}};
  function automatic string rep(int n);
    return {n{"ab"}};
  endfunction
  string t;
  initial begin
    t = {0{t}};
    t = {0{"ab"}};
  end
  if (A != "" || B.len() != 0 || C != "") $error("parameters");
  if ({0{S}} != "" || rep(0) != "") $error("expressions");
endmodule
