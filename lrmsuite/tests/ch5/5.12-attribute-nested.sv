// lrm: 5.12
// expect: error
// kind: syntax
// An attribute instance cannot hold another attribute instance.
module m;
  (* a = (* b *) *) logic c;
endmodule
