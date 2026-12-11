// lrm: 5.6 5.6.3
// expect: error
// kind: syntax
// A name that starts with "$" is a system task or function, not an identifier.
module m;
  wire $abc;
endmodule
