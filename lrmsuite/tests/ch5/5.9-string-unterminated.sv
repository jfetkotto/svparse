// lrm: 5.9
// expect: error
// kind: syntax
// error-line: 7
// A string literal cannot contain a newline unless it is escaped.
module m;
  string s = "abc
def";
endmodule
