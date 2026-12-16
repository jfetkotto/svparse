// lrm: 6.7
// expect: error
// kind: syntax
// error-line: 7
// At most one of vectored and scalared may be given.
module m;
  wire vectored scalared logic [3:0] a;
endmodule
