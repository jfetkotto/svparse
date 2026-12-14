// lrm: 5.12
// expect: error
// kind: syntax
// error-line: 7
// An attribute instance cannot hold another attribute instance.
module m;
  (* a = (* b *) *) logic c;
endmodule
