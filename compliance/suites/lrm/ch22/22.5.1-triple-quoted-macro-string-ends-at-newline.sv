// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 7
// A newline without a backslash ends the macro text, also within `""".
`define TEXT(VAL) `"""line1 VAL
line2`"""
module top;
  string s = `TEXT(FOO);
endmodule
