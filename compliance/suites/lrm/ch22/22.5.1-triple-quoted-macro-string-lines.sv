// lrm: 22.5.1
// expect: pass
// In a `""" expansion a backslash-newline is a newline, also beside an actual
// argument.
`define TEXT(VAL) `"""line1\
line2 - VAL\
line3`"""
`define ENDS(VAL) `"""\
VAL\
`"""
module top;
  if (`TEXT(FOO) != "line1\nline2 - FOO\nline3") $error("lines");
  if (`ENDS(FOO) != "\nFOO\n") $error("lines at the ends");
endmodule
