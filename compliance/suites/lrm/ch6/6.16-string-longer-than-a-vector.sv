// lrm: 6.16 11.4.12.2
// expect: pass
// A string has any length, more than a vector has bits.
module m;
  function automatic string grow(int n);
    string s = "a";
    repeat (n) s = {s, s};
    return s;
  endfunction
  localparam string S = "abcdefgh";
  localparam string A = {32768{S}}, B = {262144{"a"}}, C = grow(18);
  localparam string D = {A, "A", {0{S}}, "z"};
  if (A.len() != 262144 || A.getc(262143) != "h") $error("string operand");
  if (B.len() != 262144 || B.getc(262143) != "a") $error("literal operand");
  if (B != C || B == D) $error("function");
  if (D.len() != 262146 || D.substr(262143, 262145) != "hAz") $error("mixed");
endmodule
