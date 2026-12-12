// lrm: 6.16.8 6.16
// expect: pass
// substr(i, j) is characters i through j, or "" when the range is invalid.
module m;
  localparam string S = "Hello";
  if (S.substr(1, 3) != "ell") $error("substr");
  if (S.substr(3, 9) != "") $error("past the end");
  if (S.substr(3, 1) != "") $error("j < i");
endmodule
