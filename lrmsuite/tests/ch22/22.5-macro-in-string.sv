// lrm: 22.5.1
// expect: pass
// A macro name inside a string literal is not expanded.
`define X 5
module m;
  string s = "`X";
endmodule
