// lrm: 5.12 A.9.1
// expect: error
// kind: syntax
// error-line: 7
// An attribute name is an identifier, not a keyword.
module m;
  (* module *) logic b;
endmodule
