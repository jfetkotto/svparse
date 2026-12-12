// lrm: 7.2.1
// expect: error
// kind: semantic
// error-line: 7
// Every member of a packed struct is packed.
module m;
  struct packed { int a [2]; } s;
endmodule
