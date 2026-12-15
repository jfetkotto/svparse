// lrm: 5.9
// expect: pass
// A backslash at the end of a line continues a string onto the next.
module m;
  localparam string s = "abc\
def";
  if (s != "abcdef") $error("continuation");
endmodule
