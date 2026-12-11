// lrm: 5.9
// expect: error
// kind: syntax
// A string literal cannot contain a newline unless it is escaped.
module m;
  string s = "abc
def";
endmodule
